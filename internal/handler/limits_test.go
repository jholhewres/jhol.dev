package handler

import (
	"fmt"
	"net/http"
	"net/http/httptest"
	"testing"

	"jhol.dev/internal/analytics"
	"jhol.dev/internal/content"
	"jhol.dev/internal/views"
)

func TestAdminLimitsFailuresPerClient(t *testing.T) {
	store, err := analytics.New(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	admin := NewAdmin(store, "right")
	get := func(addr, token string) int {
		r := httptest.NewRequest("GET", "/api/admin/stats", nil)
		r.RemoteAddr = addr
		r.Header.Set("X-Admin-Token", token)
		w := httptest.NewRecorder()
		admin.getStats(w, r)
		return w.Code
	}

	for i := 0; i < 30; i++ {
		if code := get("1.1.1.1:1", "right"); code != http.StatusOK {
			t.Fatalf("right token = %d", code)
		}
	}
	for i := 0; i < 10; i++ {
		if code := get("1.1.1.1:1", "wrong"); code != http.StatusUnauthorized {
			t.Fatalf("failure %d = %d", i+1, code)
		}
	}
	if code := get("1.1.1.1:1", "wrong"); code != http.StatusTooManyRequests {
		t.Errorf("11th failure = %d", code)
	}
	if code := get("2.2.2.2:1", "right"); code != http.StatusOK {
		t.Errorf("another client = %d", code)
	}
}

func TestAdminLimitsGuessesNotEmptyRequests(t *testing.T) {
	store, err := analytics.New(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	defer store.Close()
	admin := NewAdmin(store, "right")
	get := func(addr, token string) int {
		r := httptest.NewRequest("GET", "/api/admin/stats", nil)
		r.RemoteAddr = addr
		r.Header.Set("X-Admin-Token", token)
		w := httptest.NewRecorder()
		admin.getStats(w, r)
		return w.Code
	}

	for i := 0; i < 30; i++ {
		get("192.0.2.1:1", "")
	}
	if code := get("192.0.2.1:1", "right"); code != http.StatusOK {
		t.Errorf("right token after empty requests = %d", code)
	}

	refused := 0
	for i := 0; i < 300; i++ {
		if get(fmt.Sprintf("[2001:db8:1:%x::1]:1", i), "wrong") == http.StatusTooManyRequests {
			refused++
		}
	}
	if refused != 200 {
		t.Errorf("%d of 300 guesses refused, want 200", refused)
	}
}

func TestOtherSitesCannotPost(t *testing.T) {
	v, err := views.New(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	store := &content.Store{PostMap: map[string]map[string]content.Post{"en": {"post": {Slug: "post"}}}}
	mux := http.NewServeMux()
	NewAPI(store, t.TempDir(), v).RegisterRoutes(mux)
	for _, path := range []string{"/api/posts/post/like", "/api/posts/post/view"} {
		for site, want := range map[string]int{"cross-site": http.StatusForbidden, "same-origin": http.StatusOK, "": http.StatusOK} {
			r := httptest.NewRequest("POST", path, nil)
			if site != "" {
				r.Header.Set("Sec-Fetch-Site", site)
			}
			w := httptest.NewRecorder()
			mux.ServeHTTP(w, r)
			if w.Code != want {
				t.Errorf("%s from %q = %d, want %d", path, site, w.Code, want)
			}
		}
	}
}
