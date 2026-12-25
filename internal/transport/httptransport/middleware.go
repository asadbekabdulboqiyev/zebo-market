package httptransport

import (
	"context"
	"net/http"
	"strings"
	"time"

	"github.com/zebo-market/zebo-market/internal/auth"
)

type ctxKey string

const ctxInitData ctxKey = "initData"

func InitDataFromContext(ctx context.Context) *auth.InitData {
	v, _ := ctx.Value(ctxInitData).(*auth.InitData)
	return v
}

// WebAppAuth validates Telegram Mini App initData from Authorization header.
// Header format: "tma <initDataRaw>"
func WebAppAuth(botToken string, maxAge time.Duration) func(http.Handler) http.Handler {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			h := r.Header.Get("Authorization")
			if h == "" {
				// also allow query param for simple GET cases (not recommended, but handy for dev)
				h = r.URL.Query().Get("initData")
				if h != "" {
					h = "tma " + h
				}
			}
			if !strings.HasPrefix(h, "tma ") {
				http.Error(w, "missing telegram initData", http.StatusUnauthorized)
				return
			}
			raw := strings.TrimPrefix(h, "tma ")
			data, err := auth.ValidateInitData(raw, botToken, maxAge)
			if err != nil {
				http.Error(w, "invalid initData: "+err.Error(), http.StatusUnauthorized)
				return
			}
			ctx := context.WithValue(r.Context(), ctxInitData, data)
			next.ServeHTTP(w, r.WithContext(ctx))
		})
	}
}

// OptionalWebAppAuth validates initData if present, but doesn't require it.
func OptionalWebAppAuth(botToken string, maxAge time.Duration) func(http.Handler) http.Handler {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			h := r.Header.Get("Authorization")
			if strings.HasPrefix(h, "tma ") {
				raw := strings.TrimPrefix(h, "tma ")
				data, err := auth.ValidateInitData(raw, botToken, maxAge)
				if err == nil {
					r = r.WithContext(context.WithValue(r.Context(), ctxInitData, data))
				}
			}
			next.ServeHTTP(w, r)
		})
	}
}
