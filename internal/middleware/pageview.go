package middleware

import (
	"net/http"
	"net/url"
	"strings"
	"time"

	"jhol.dev/internal/analytics"
	"jhol.dev/internal/uaclass"
)

var skipPrefixes = []string{
	"/api/",
	"/assets/",
	"/sitemap.xml",
	"/rss.xml",
	"/robots.txt",
	"/favicon.ico",
	"/og-blog.png",
	"/avatar.jpg",
}

// PageView records page view events into the analytics store.
// The client address only limits how many views one client records per minute
// and per day; it stays in memory and is never stored.
func PageView(store *analytics.Store) func(http.Handler) http.Handler {
	perMinute := NewRateLimiter(60, time.Minute)
	perDay := NewRateLimiter(2000, 24*time.Hour)
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			rec := &statusRecorder{ResponseWriter: w}
			next.ServeHTTP(rec, r)

			// Only pages that exist: any other path is chosen by the client.
			if r.Method != http.MethodGet || (rec.status != 0 && rec.status != http.StatusOK && rec.status != http.StatusNotModified) {
				return
			}

			path := r.URL.Path

			// Skip excluded prefixes
			for _, prefix := range skipPrefixes {
				if strings.HasPrefix(path, prefix) || path == prefix {
					return
				}
			}

			// Skip crawlers
			if uaclass.IsCrawler(r.UserAgent()) {
				return
			}

			if ip := ClientIP(r); !perMinute.Allow(ip) || !perDay.Allow(ip) {
				store.Refuse()
				return
			}

			country := r.Header.Get("CF-IPCountry")
			if country == "" {
				country = "XX"
			}

			city := r.Header.Get("CF-IPCity") // "" if missing — optional

			referer := parseRefererHost(r.Referer(), r.Host)

			e := analytics.Event{
				Path:    path,
				Country: country,
				City:    city,
				Referer: referer,
				UAClass: uaclass.ClassifyUA(r.UserAgent()),
				Ts:      time.Now().Unix(),
			}

			store.Record(e)
		})
	}
}

// parseRefererHost returns the hostname of the referer URL,
// or "" if it is the same host as the request or unparseable.
func parseRefererHost(referer, requestHost string) string {
	if referer == "" {
		return ""
	}
	u, err := url.Parse(referer)
	if err != nil {
		return ""
	}
	host := u.Hostname()
	// Strip port from requestHost for comparison
	reqHost := requestHost
	if idx := strings.LastIndex(reqHost, ":"); idx != -1 {
		reqHost = reqHost[:idx]
	}
	if host == "" || host == reqHost {
		return ""
	}
	return host
}
