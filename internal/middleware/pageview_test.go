package middleware

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"jhol.dev/internal/analytics"
)

// nopHandler is a minimal http.Handler that does nothing.
var nopHandler = http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {})

func newStore(t *testing.T) *analytics.Store {
	t.Helper()
	s, err := analytics.New(t.TempDir())
	if err != nil {
		t.Fatalf("analytics.New: %v", err)
	}
	return s
}

func TestPageViewSkipsAPI(t *testing.T) {
	store := newStore(t)
	h := PageView(store)(nopHandler)

	req := httptest.NewRequest(http.MethodGet, "/api/posts", nil)
	req.Header.Set("User-Agent", "Mozilla/5.0 Chrome/120")
	h.ServeHTTP(httptest.NewRecorder(), req)

	// Give goroutine time to run (it won't, because we return early)
	time.Sleep(10 * time.Millisecond)

	st := store.Stats(24 * time.Hour)
	if st.Total != 0 {
		t.Errorf("expected 0 events for /api/ path, got %d", st.Total)
	}
}

func TestPageViewSkipsCrawler(t *testing.T) {
	store := newStore(t)
	h := PageView(store)(nopHandler)

	req := httptest.NewRequest(http.MethodGet, "/blog/foo", nil)
	req.Header.Set("User-Agent", "Googlebot/2.1 (+http://www.google.com/bot.html)")
	h.ServeHTTP(httptest.NewRecorder(), req)

	time.Sleep(10 * time.Millisecond)

	st := store.Stats(24 * time.Hour)
	if st.Total != 0 {
		t.Errorf("expected 0 events for crawler UA, got %d", st.Total)
	}
}

func TestPageViewRecordsCountry(t *testing.T) {
	store := newStore(t)
	h := PageView(store)(nopHandler)

	req := httptest.NewRequest(http.MethodGet, "/blog/foo", nil)
	req.Header.Set("User-Agent", "Mozilla/5.0 Chrome/120")
	req.Header.Set("CF-IPCountry", "BR")
	h.ServeHTTP(httptest.NewRecorder(), req)

	if err := store.Close(); err != nil {
		t.Fatal(err)
	}

	st := store.Stats(24 * time.Hour)
	if st.Total != 1 {
		t.Fatalf("expected 1 event, got %d", st.Total)
	}
	if st.ByCountry["BR"] != 1 {
		t.Errorf("expected country BR=1, got %v", st.ByCountry)
	}
}

func TestPageViewDoesNotPersistIP(t *testing.T) {
	dir := t.TempDir()
	store, err := analytics.New(dir)
	if err != nil {
		t.Fatal(err)
	}
	h := PageView(store)(nopHandler)

	// Use a recognizable fake IP in RemoteAddr
	req := httptest.NewRequest(http.MethodGet, "/blog/foo", nil)
	req.RemoteAddr = "192.168.99.1:1234"
	req.Header.Set("User-Agent", "Mozilla/5.0 Chrome/120")
	req.Header.Set("CF-IPCountry", "BR")
	h.ServeHTTP(httptest.NewRecorder(), req)

	if err := store.Close(); err != nil {
		t.Fatal(err)
	}

	// Read the raw JSON file and verify the IP does not appear
	raw, err := os.ReadFile(filepath.Join(dir, "visits.json"))
	if err != nil {
		t.Fatalf("could not read visits.json: %v", err)
	}

	if strings.Contains(string(raw), "192.168.99.1") {
		t.Error("SECURITY: visits.json must not contain the client IP address")
	}

	// Also verify via struct: no IP field should be present in any event object
	var ff struct {
		Events []map[string]interface{} `json:"events"`
	}
	if err := json.Unmarshal(raw, &ff); err != nil {
		t.Fatal(err)
	}
	if len(ff.Events) == 0 {
		t.Fatal("expected at least one event in visits.json")
	}
	for _, ev := range ff.Events {
		for _, forbidden := range []string{"ip", "remote_addr", "addr", "connecting_ip"} {
			if _, ok := ev[forbidden]; ok {
				t.Errorf("event JSON must not have field %q", forbidden)
			}
		}
	}
}

func TestPageViewRecordsOnlyPagesThatExist(t *testing.T) {
	dir := t.TempDir()
	store, err := analytics.New(dir)
	if err != nil {
		t.Fatal(err)
	}
	h := PageView(store)(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/about" {
			w.WriteHeader(http.StatusNotFound)
		}
	}))

	long := strings.Repeat("a", 7000)
	for _, path := range []string{"/" + long, "/other", "/about"} {
		req := httptest.NewRequest(http.MethodGet, path, nil)
		req.Header.Set("User-Agent", "Mozilla/5.0 Chrome/120")
		req.Header.Set("Referer", "https://"+long+"/")
		req.Header.Set("CF-IPCity", long)
		h.ServeHTTP(httptest.NewRecorder(), req)
	}
	if err := store.Close(); err != nil {
		t.Fatal(err)
	}

	st := store.Stats(24 * time.Hour)
	if st.Total != 1 || st.ByPath["/about"] != 1 {
		t.Errorf("expected only /about, got %v", st.ByPath)
	}
	if fi, err := os.Stat(filepath.Join(dir, "visits.json")); err != nil || fi.Size() > 1000 {
		t.Errorf("visits.json not bounded: %v %v", fi, err)
	}
}

func TestPageViewLimitsEachClient(t *testing.T) {
	store := newStore(t)
	h := PageView(store)(nopHandler)
	for _, addr := range []string{"1.1.1.1:1", "2.2.2.2:1"} {
		for i := 0; i < 100; i++ {
			req := httptest.NewRequest(http.MethodGet, "/about", nil)
			req.RemoteAddr = addr
			h.ServeHTTP(httptest.NewRecorder(), req)
		}
	}
	if err := store.Close(); err != nil {
		t.Fatal(err)
	}
	if n := store.Stats(24 * time.Hour).Total; n != 120 {
		t.Errorf("recorded %d views, want 60 per client", n)
	}
}

func TestPageViewDoesNotWritePerView(t *testing.T) {
	dir := t.TempDir()
	store, err := analytics.New(dir)
	if err != nil {
		t.Fatal(err)
	}
	h := PageView(store)(nopHandler)
	for i := 0; i < 20; i++ {
		h.ServeHTTP(httptest.NewRecorder(), httptest.NewRequest(http.MethodGet, "/about", nil))
	}
	for deadline := time.Now().Add(2 * time.Second); store.Stats(time.Hour).Total < 20; {
		if time.Now().After(deadline) {
			t.Fatal("views not recorded")
		}
		time.Sleep(time.Millisecond)
	}
	// All are in memory and the flush period has not ended: nothing written yet.
	if _, err := os.Stat(filepath.Join(dir, "visits.json")); !os.IsNotExist(err) {
		t.Errorf("visits.json written before the flush period: %v", err)
	}
	if err := store.Close(); err != nil {
		t.Fatal(err)
	}
	if _, err := os.Stat(filepath.Join(dir, "visits.json")); err != nil {
		t.Error(err)
	}
}
