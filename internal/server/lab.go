package server

import (
	"net"
	"net/http"
	"sync"
	"time"
)

// ---- rate limiting (token bucket per client IP) ----

type bucket struct {
	tokens float64
	last   time.Time
}

type rateLimiter struct {
	mu     sync.Mutex
	ips    map[string]*bucket
	perMin float64
}

func newRateLimiter(perMin int) *rateLimiter {
	return &rateLimiter{ips: map[string]*bucket{}, perMin: float64(perMin)}
}

func (rl *rateLimiter) allow(ip string) bool {
	rl.mu.Lock()
	defer rl.mu.Unlock()
	now := time.Now()
	b, ok := rl.ips[ip]
	if !ok {
		rl.ips[ip] = &bucket{tokens: rl.perMin - 1, last: now}
		return true
	}
	b.tokens += now.Sub(b.last).Seconds() * (rl.perMin / 60.0)
	if b.tokens > rl.perMin {
		b.tokens = rl.perMin
	}
	b.last = now
	if b.tokens >= 1 {
		b.tokens--
		return true
	}
	return false
}

// prune forgets clients that have been quiet long enough to be back at a full
// bucket, so the table does not grow for as long as the process lives.
func (rl *rateLimiter) prune() {
	rl.mu.Lock()
	defer rl.mu.Unlock()
	cutoff := time.Now().Add(-2 * time.Minute)
	for ip, b := range rl.ips {
		if b.last.Before(cutoff) {
			delete(rl.ips, ip)
		}
	}
}

func (rl *rateLimiter) middleware(next http.Handler) http.Handler {
	go func() {
		for range time.Tick(5 * time.Minute) {
			rl.prune()
		}
	}()
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		// Static files of the site are free: one page load fetches dozens.
		if !isAsset(r.URL.Path) && !rl.allow(clientIP(r)) {
			http.Error(w, "rate limit exceeded — slow down", http.StatusTooManyRequests)
			return
		}
		next.ServeHTTP(w, r)
	})
}

func clientIP(r *http.Request) string {
	if xff := r.Header.Get("X-Forwarded-For"); xff != "" {
		if i := indexComma(xff); i >= 0 {
			return trim(xff[:i])
		}
		return trim(xff)
	}
	host, _, err := net.SplitHostPort(r.RemoteAddr)
	if err != nil {
		return r.RemoteAddr
	}
	return host
}

func indexComma(s string) int {
	for i := 0; i < len(s); i++ {
		if s[i] == ',' {
			return i
		}
	}
	return -1
}

func trim(s string) string {
	for len(s) > 0 && s[0] == ' ' {
		s = s[1:]
	}
	for len(s) > 0 && s[len(s)-1] == ' ' {
		s = s[:len(s)-1]
	}
	return s
}
