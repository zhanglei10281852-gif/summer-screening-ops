package middleware

import (
	"github.com/zhanglei10281852-gif/summer-screening-ops/internal/metrics"
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestRequestIDAndIdentity(t *testing.T) {
	registry := metrics.New()
	handler := RequestID(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if GetRequestID(r.Context()) == "" {
			t.Error("missing request id")
		}
		ctx := WithIdentity(r.Context(), "u", "planner")
		u, role := Identity(ctx)
		if u != "u" || role != "planner" {
			t.Errorf("identity %s %s", u, role)
		}
		w.WriteHeader(204)
	}), registry)
	rec := httptest.NewRecorder()
	handler.ServeHTTP(rec, httptest.NewRequest("GET", "/", nil))
	if rec.Code != 204 || rec.Header().Get("X-Request-ID") == "" {
		t.Fatal(rec.Code, rec.Header())
	}
	if registry.Requests.Load() != 1 {
		t.Fatal(registry.Requests.Load())
	}
}
