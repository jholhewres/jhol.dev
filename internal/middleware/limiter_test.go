package middleware

import (
	"fmt"
	"net/http/httptest"
	"testing"
	"time"
)

func TestClientIPGroupsIPv6(t *testing.T) {
	r := httptest.NewRequest("GET", "/", nil)
	for addr, want := range map[string]string{
		"[2001:db8:1:2::1]:1":   "2001:db8:1:2::/64",
		"[2001:db8:1:2:9::7]:1": "2001:db8:1:2::/64",
		"[2001:db8:1:3::1]:1":   "2001:db8:1:3::/64",
		"[::ffff:192.0.2.1]:1":  "192.0.2.1",
		"192.0.2.1:1":           "192.0.2.1",
	} {
		r.RemoteAddr = addr
		if got := ClientIP(r); got != want {
			t.Errorf("%s: got %s, want %s", addr, got, want)
		}
	}
}

func TestTrustProxies(t *testing.T) {
	before := trustedProxies
	t.Cleanup(func() { trustedProxies = before })

	r := httptest.NewRequest("GET", "/", nil)
	r.RemoteAddr = "192.0.2.10:1"
	r.Header.Set("X-Real-IP", "198.51.100.7")
	if got := ClientIP(r); got != "192.0.2.10" {
		t.Errorf("unknown peer: got %s", got)
	}
	if err := TrustProxies("192.0.2.10, 203.0.113.0/24"); err != nil {
		t.Fatal(err)
	}
	if got := ClientIP(r); got != "198.51.100.7" {
		t.Errorf("trusted peer: got %s", got)
	}
	if TrustProxies("proxy") == nil {
		t.Error("a name was accepted")
	}
}

func TestRateLimiterWindowAndKeys(t *testing.T) {
	rl := NewRateLimiter(2, time.Hour)
	for i, want := range []bool{true, true, false, false} {
		if got := rl.Allow("a"); got != want {
			t.Errorf("request %d: got %v", i, got)
		}
	}
	rl.visitors["a"].start = time.Now().Add(-2 * time.Hour)
	if !rl.Allow("a") {
		t.Error("refused in a new window")
	}
	rl.Forgive("a")
	if !rl.Allow("a") || !rl.Allow("a") || rl.Allow("a") {
		t.Error("a forgiven request still counts")
	}

	for i := 0; i < maxKeys+10; i++ {
		rl.Allow(fmt.Sprint(i))
	}
	if len(rl.visitors) != maxKeys {
		t.Errorf("%d keys, want %d", len(rl.visitors), maxKeys)
	}
}
