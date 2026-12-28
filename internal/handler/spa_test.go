package handler

import (
	"net/http/httptest"
	"testing"
	"testing/fstest"

	"jhol.dev/internal/content"
)

func TestSPAStatusByRoute(t *testing.T) {
	spa := NewSPA(
		fstest.MapFS{"index.html": {Data: []byte("<html></html>")}},
		&content.Store{PostDirs: map[string]string{"real-post": "dir"}},
	)
	for path, want := range map[string]int{
		"/about":           200,
		"/blog/real-post":  200,
		"/blog/real-post/": 200,
		"/blog/made-up":    404,
		"/blog/":           404,
		"/anything":        404,
	} {
		w := httptest.NewRecorder()
		spa.ServeHTTP(w, httptest.NewRequest("GET", path, nil))
		if w.Code != want {
			t.Errorf("%s = %d, want %d", path, w.Code, want)
		}
	}
}

func TestMovedPostRedirects(t *testing.T) {
	spa := NewSPA(
		fstest.MapFS{"index.html": {Data: []byte("<html></html>")}},
		&content.Store{
			PostDirs: map[string]string{"new-post": "dir"},
			Aliases:  map[string]string{"old-post": "new-post", "new-post": "new-post"},
		},
	)
	for path, want := range map[string]string{
		"/blog/old-post":   "/blog/new-post",
		"/blog/old-post/":  "/blog/new-post",
		"/blog/new-post":   "",
		"/blog/old-post/x": "",
		"/old-post":        "",
	} {
		w := httptest.NewRecorder()
		spa.ServeHTTP(w, httptest.NewRequest("GET", path, nil))
		if got := w.Header().Get("Location"); got != want || (want != "") != (w.Code == 301) {
			t.Errorf("%s = %d to %q, want %q", path, w.Code, got, want)
		}
	}
}
