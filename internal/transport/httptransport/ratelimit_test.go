package httptransport

import (
	"net/http"
	"net/http/httptest"
	"testing"
	"time"
)

func TestRateLimit(t *testing.T) {
	rl := newRateLimiter(2, time.Minute)
	if !rl.allow("a") || !rl.allow("a") { t.Fatal("first two should pass") }
	if rl.allow("a") { t.Fatal("third should be limited") }
	if !rl.allow("b") { t.Fatal("other key should pass") }
}

func TestRateLimitMiddleware(t *testing.T) {
	h := RateLimit(1, time.Minute)(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) { w.WriteHeader(200) }))
	req := httptest.NewRequest("GET", "/x", nil)
	req.RemoteAddr = "1.2.3.4:1234"
	rr := httptest.NewRecorder()
	h.ServeHTTP(rr, req)
	if rr.Code != 200 { t.Fatalf("expected 200 got %d", rr.Code) }
	rr2 := httptest.NewRecorder()
	h.ServeHTTP(rr2, req)
	if rr2.Code != 429 { t.Fatalf("expected 429 got %d", rr2.Code) }
}
