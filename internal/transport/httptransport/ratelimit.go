package httptransport

import (
	"net/http"
	"sync"
	"time"
)

type rlEntry struct { count int; reset time.Time }
type rateLimiter struct { mu sync.Mutex; m map[string]rlEntry; limit int; window time.Duration }

func newRateLimiter(limit int, window time.Duration) *rateLimiter {
	return &rateLimiter{m: map[string]rlEntry{}, limit: limit, window: window}
}

func (rl *rateLimiter) allow(key string) bool {
	rl.mu.Lock(); defer rl.mu.Unlock()
	now := time.Now()
	e := rl.m[key]
	if now.After(e.reset) { e = rlEntry{count:0, reset: now.Add(rl.window)} }
	e.count++
	rl.m[key] = e
	return e.count <= rl.limit
}

func RateLimit(limit int, window time.Duration) func(http.Handler) http.Handler {
	rl := newRateLimiter(limit, window)
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			ip := r.Header.Get("CF-Connecting-IP")
			if ip == "" { ip = r.Header.Get("X-Forwarded-For") }
			if ip == "" { ip = r.RemoteAddr }
			if !rl.allow(ip+"|"+r.URL.Path) { http.Error(w, "rate limit", http.StatusTooManyRequests); return }
			next.ServeHTTP(w,r)
		})
	}
}
