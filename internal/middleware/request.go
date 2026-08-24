package middleware

import (
	"context"
	"crypto/rand"
	"encoding/hex"
	"github.com/zhanglei10281852-gif/summer-screening-ops/internal/metrics"
	"net/http"
	"time"
)

type key string

const (
	RequestIDKey key = "request_id"
	UserIDKey    key = "user_id"
	RoleKey      key = "role"
)

func RequestID(next http.Handler, registry *metrics.Registry) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		registry.Requests.Add(1)
		b := make([]byte, 8)
		_, _ = rand.Read(b)
		id := hex.EncodeToString(b)
		ctx := context.WithValue(r.Context(), RequestIDKey, id)
		w.Header().Set("X-Request-ID", id)
		start := time.Now()
		next.ServeHTTP(w, r.WithContext(ctx))
		if time.Since(start) > 5*time.Second {
			registry.Errors.Add(1)
		}
	})
}
func GetRequestID(ctx context.Context) string { v, _ := ctx.Value(RequestIDKey).(string); return v }
func WithIdentity(ctx context.Context, userID, role string) context.Context {
	ctx = context.WithValue(ctx, UserIDKey, userID)
	return context.WithValue(ctx, RoleKey, role)
}
func Identity(ctx context.Context) (string, string) {
	u, _ := ctx.Value(UserIDKey).(string)
	r, _ := ctx.Value(RoleKey).(string)
	return u, r
}
