package middleware

import (
	"compress/gzip"
	"crypto/sha256"
	"fmt"
	"io"
	"log"
	"net"
	"net/http"
	"net/netip"
	"strings"
	"sync"
	"time"
)

// statusRecorder wraps ResponseWriter to capture status code and bytes written.
type statusRecorder struct {
	http.ResponseWriter
	status int
	bytes  int
}

func (r *statusRecorder) WriteHeader(code int) {
	r.status = code
	r.ResponseWriter.WriteHeader(code)
}

func (r *statusRecorder) Write(b []byte) (int, error) {
	if r.status == 0 {
		r.status = http.StatusOK
	}
	n, err := r.ResponseWriter.Write(b)
	r.bytes += n
	return n, err
}

// Logger writes a structured access log line per request.
// Format: "METHOD PATH STATUS DURATION COUNTRY UA"
// Uses CF-IPCountry when present (no IP is logged).
func Logger(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		start := time.Now()
		rec := &statusRecorder{ResponseWriter: w, status: 0}
		next.ServeHTTP(rec, r)
		country := r.Header.Get("CF-IPCountry")
		if country == "" {
			country = "-"
		}
		log.Printf("%s %s %d %s %s %q",
			clip(r.Method, 16),
			clip(r.URL.EscapedPath(), 200),
			rec.status,
			time.Since(start).Round(time.Millisecond),
			clip(country, 2),
			clip(r.UserAgent(), 60),
		)
	})
}

func clip(s string, n int) string {
	if len(s) > n {
		return s[:n]
	}
	return s
}

// Chain applies middleware in order (outermost first).
func Chain(h http.Handler, mws ...func(http.Handler) http.Handler) http.Handler {
	for i := len(mws) - 1; i >= 0; i-- {
		h = mws[i](h)
	}
	return h
}

// SecurityHeaders adds standard security headers to every response.
func SecurityHeaders(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("X-Content-Type-Options", "nosniff")
		w.Header().Set("X-Frame-Options", "DENY")
		w.Header().Set("Referrer-Policy", "strict-origin-when-cross-origin")
		w.Header().Set("Permissions-Policy", "camera=(), microphone=(), geolocation=()")
		w.Header().Set("X-XSS-Protection", "1; mode=block")
		// HSTS — only if behind TLS (Cloudflare handles this, but good defense-in-depth)
		if r.TLS != nil || r.Header.Get("X-Forwarded-Proto") == "https" {
			w.Header().Set("Strict-Transport-Security", "max-age=31536000; includeSubDomains")
		}
		next.ServeHTTP(w, r)
	})
}

// Gzip compresses responses for clients that accept it.
func Gzip(next http.Handler) http.Handler {
	pool := sync.Pool{
		New: func() interface{} {
			gz, _ := gzip.NewWriterLevel(nil, gzip.DefaultCompression)
			return gz
		},
	}

	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if !strings.Contains(r.Header.Get("Accept-Encoding"), "gzip") {
			next.ServeHTTP(w, r)
			return
		}

		gz := pool.Get().(*gzip.Writer)
		defer pool.Put(gz)
		gz.Reset(w)

		w.Header().Set("Content-Encoding", "gzip")
		w.Header().Del("Content-Length")

		gzw := &gzipResponseWriter{Writer: gz, ResponseWriter: w}
		next.ServeHTTP(gzw, r)
		gz.Close()
	})
}

type gzipResponseWriter struct {
	io.Writer
	http.ResponseWriter
}

func (w *gzipResponseWriter) Write(b []byte) (int, error) {
	return w.Writer.Write(b)
}

// CacheAPI adds Cache-Control headers to API responses.
func CacheAPI(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		path := r.URL.Path

		switch {
		case path == "/api/posts" || path == "/api/projects" || path == "/api/experience" || path == "/api/about":
			w.Header().Set("Cache-Control", "public, max-age=300") // 5 min
		case strings.HasPrefix(path, "/api/posts/") && !strings.HasSuffix(path, "/like") && !strings.HasSuffix(path, "/likes"):
			w.Header().Set("Cache-Control", "public, max-age=3600") // 1 hour
		}

		next.ServeHTTP(w, r)

		// ETag for GET API responses
		if r.Method == http.MethodGet && strings.HasPrefix(path, "/api/") {
			// ETag is best-effort; we hash the path+query for a simple version-based ETag
			// Real ETag would require buffering the response, this is a lightweight approach
		}
	})
}

// RateLimiter counts requests per client, as ClientIP names it, in fixed windows.
type RateLimiter struct {
	mu       sync.Mutex
	visitors map[string]*visitor
	rate     int           // max requests per window
	window   time.Duration // time window
}

type visitor struct {
	count int
	start time.Time
}

// NewRateLimiter creates a rate limiter (e.g., 10 requests per minute).
func NewRateLimiter(rate int, window time.Duration) *RateLimiter {
	rl := &RateLimiter{
		visitors: make(map[string]*visitor),
		rate:     rate,
		window:   window,
	}
	// Cleanup goroutine
	go func() {
		for {
			time.Sleep(window)
			rl.mu.Lock()
			for ip, v := range rl.visitors {
				if time.Since(v.start) > window {
					delete(rl.visitors, ip)
				}
			}
			rl.mu.Unlock()
		}
	}()
	return rl
}

// Middleware returns a rate limiting middleware for POST requests.
func (rl *RateLimiter) Middleware(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPost {
			next.ServeHTTP(w, r)
			return
		}

		if !rl.Allow(ClientIP(r)) {
			rl.Reject(w)
			return
		}
		next.ServeHTTP(w, r)
	})
}

// maxKeys bounds the clients one limiter follows; past it, a new one takes the
// place of any other, so nobody is refused for being new.
const maxKeys = 100000

// Allow counts one request for key and reports whether it is within the rate.
func (rl *RateLimiter) Allow(key string) bool {
	rl.mu.Lock()
	defer rl.mu.Unlock()

	v, exists := rl.visitors[key]
	if !exists && len(rl.visitors) >= maxKeys {
		for other := range rl.visitors {
			delete(rl.visitors, other)
			break
		}
	}
	if !exists || time.Since(v.start) > rl.window {
		rl.visitors[key] = &visitor{count: 1, start: time.Now()}
		return true
	}
	if v.count >= rl.rate {
		return false
	}
	v.count++
	return true
}

// Forgive takes back one request that Allow counted for key.
func (rl *RateLimiter) Forgive(key string) {
	rl.mu.Lock()
	defer rl.mu.Unlock()

	if v, exists := rl.visitors[key]; exists && v.count > 0 {
		v.count--
	}
}

// Reject answers 429.
func (rl *RateLimiter) Reject(w http.ResponseWriter) {
	w.Header().Set("Retry-After", fmt.Sprintf("%d", int(rl.window.Seconds())))
	http.Error(w, "Too many requests", http.StatusTooManyRequests)
}

var trustedProxies = []netip.Prefix{
	netip.MustParsePrefix("127.0.0.0/8"),
	netip.MustParsePrefix("::1/128"),
}

// TrustProxies adds reverse proxies, as comma-separated addresses or CIDRs, to
// the loopback ones. Call it before serving. Each must set X-Real-IP on every
// request, replacing what the client sent.
func TrustProxies(list string) error {
	for _, s := range strings.Split(list, ",") {
		if s = strings.TrimSpace(s); s == "" {
			continue
		}
		p, err := netip.ParsePrefix(s)
		if err != nil {
			addr, err := netip.ParseAddr(s)
			if err != nil {
				return fmt.Errorf("trusted proxy %q is not an address or CIDR", s)
			}
			p = netip.PrefixFrom(addr, addr.BitLen())
		}
		trustedProxies = append(trustedProxies, p)
	}
	return nil
}

// ClientIP returns what identifies a client in the limits: its IPv4 address, or
// its IPv6 /64, since one client usually holds a whole /64. X-Real-IP counts
// only when it comes from a trusted proxy; any other forwarding header is
// written by the client and is ignored.
func ClientIP(r *http.Request) string { return clientKey(r, 64) }

// ClientSite is ClientIP with an IPv6 address cut to its /48, the most one
// customer is usually given.
func ClientSite(r *http.Request) string { return clientKey(r, 48) }

func clientKey(r *http.Request, bits int) string {
	host, _, err := net.SplitHostPort(r.RemoteAddr)
	if err != nil {
		host = r.RemoteAddr
	}
	addr, err := netip.ParseAddr(host)
	if err != nil {
		return host
	}
	addr = addr.Unmap()
	for _, p := range trustedProxies {
		if p.Contains(addr) {
			if real, err := netip.ParseAddr(r.Header.Get("X-Real-IP")); err == nil {
				addr = real.Unmap()
			}
			break
		}
	}
	if addr.Is6() {
		return netip.PrefixFrom(addr.WithZone(""), bits).Masked().String()
	}
	return addr.String()
}

// ETag generates an ETag header from content bytes.
func ETag(content []byte) string {
	h := sha256.Sum256(content)
	return fmt.Sprintf(`"%x"`, h[:8])
}
