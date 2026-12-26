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

func (rl *rateLimiter) middleware(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if !rl.allow(clientIP(r)) {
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
