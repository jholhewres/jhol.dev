package handler

import (
	"crypto/subtle"
	"net/http"
	"time"

	"jhol.dev/internal/analytics"
	"jhol.dev/internal/middleware"
)

// Admin handles the admin stats endpoint.
type Admin struct {
	analytics *analytics.Store
	token     string
	failures  *middleware.RateLimiter // per client
	sites     *middleware.RateLimiter // per IPv6 /48
}

// NewAdmin creates an Admin handler.
func NewAdmin(store *analytics.Store, token string) *Admin {
	return &Admin{
		analytics: store,
		token:     token,
		failures:  middleware.NewRateLimiter(10, time.Minute),
		sites:     middleware.NewRateLimiter(100, time.Minute),
	}
}

// RegisterRoutes registers the admin API route on the given mux.
func (a *Admin) RegisterRoutes(mux *http.ServeMux) {
	mux.HandleFunc("GET /api/admin/stats", a.getStats)
}

func (a *Admin) getStats(w http.ResponseWriter, r *http.Request) {
	if a.token == "" {
		http.Error(w, "admin disabled", http.StatusServiceUnavailable)
		return
	}

	// Not a guess: another page can make a browser send this, but not the header.
	provided := r.Header.Get("X-Admin-Token")
	if provided == "" {
		http.Error(w, "unauthorized", http.StatusUnauthorized)
		return
	}

	ip, site := middleware.ClientIP(r), middleware.ClientSite(r)
	// Counted before the token is compared, so guesses in flight together count too.
	if !a.failures.Allow(ip) || !a.sites.Allow(site) {
		a.failures.Reject(w)
		return
	}

	if subtle.ConstantTimeCompare([]byte(provided), []byte(a.token)) != 1 {
		http.Error(w, "unauthorized", http.StatusUnauthorized)
		return
	}

	a.failures.Forgive(ip)
	a.sites.Forgive(site)
	w.Header().Set("Cache-Control", "no-store")
	writeJSON(w, a.analytics.Stats(24*time.Hour))
}
