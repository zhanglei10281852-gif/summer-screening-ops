package httpapi

import (
	"bytes"
	"context"
	"encoding/json"
	"github.com/zhanglei10281852-gif/summer-screening-ops/internal/db"
	"github.com/zhanglei10281852-gif/summer-screening-ops/internal/domain"
	"github.com/zhanglei10281852-gif/summer-screening-ops/internal/identity"
	"github.com/zhanglei10281852-gif/summer-screening-ops/internal/metrics"
	"github.com/zhanglei10281852-gif/summer-screening-ops/internal/repository"
	"github.com/zhanglei10281852-gif/summer-screening-ops/internal/service"
	"net/http"
	"net/http/httptest"
	"path/filepath"
	"testing"
	"time"
)

type apiFixture struct {
	handler  http.Handler
	database *db.Database
}

func newAPI(t *testing.T) apiFixture {
	t.Helper()
	ctx := context.Background()
	database, err := db.Open(ctx, filepath.Join(t.TempDir(), "db"))
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { database.Close() })
	users := repository.UserRepo{DB: database.SQL}
	if err := users.EnsureDefaults(ctx, identity.HashPassword("summer-pass")); err != nil {
		t.Fatal(err)
	}
	sessions := repository.SessionRepo{DB: database.SQL}
	films := repository.FilmRepo{DB: database.SQL}
	plans := repository.PlanRepo{DB: database.SQL}
	registry := metrics.New()
	server := &Server{Auth: service.AuthService{Users: users, Sessions: sessions, SessionTTL: time.Hour}, Films: service.FilmService{Films: films}, Plans: service.PlanService{Plans: plans, Films: films}, Metrics: registry, Ready: database.Ping}
	return apiFixture{server.Handler(), database}
}
func request(t *testing.T, h http.Handler, method, path string, body any, token string) *httptest.ResponseRecorder {
	t.Helper()
	var data []byte
	if body != nil {
		data, _ = json.Marshal(body)
	}
	req := httptest.NewRequest(method, path, bytes.NewReader(data))
	if token != "" {
		req.Header.Set("Authorization", "Bearer "+token)
	}
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, req)
	return rec
}
func loginHTTP(t *testing.T, h http.Handler) string {
	t.Helper()
	rec := request(t, h, "POST", "/v1/auth/login", map[string]string{"email": "planner@example.com", "password": "summer-pass"}, "")
	if rec.Code != 200 {
		t.Fatalf("login status=%d body=%s", rec.Code, rec.Body.String())
	}
	var out struct {
		Token string `json:"token"`
	}
	if err := json.Unmarshal(rec.Body.Bytes(), &out); err != nil {
		t.Fatal(err)
	}
	return out.Token
}

func TestHealthAndReady(t *testing.T) {
	f := newAPI(t)
	for _, path := range []string{"/healthz", "/readyz"} {
		rec := request(t, f.handler, "GET", path, nil, "")
		if rec.Code != 200 {
			t.Fatalf("%s status=%d", path, rec.Code)
		}
		if rec.Header().Get("X-Request-ID") == "" {
			t.Fatalf("%s missing request id", path)
		}
	}
}
func TestLoginLogout(t *testing.T) {
	f := newAPI(t)
	token := loginHTTP(t, f.handler)
	rec := request(t, f.handler, "POST", "/v1/auth/logout", nil, token)
	if rec.Code != 200 {
		t.Fatalf("logout=%d", rec.Code)
	}
	rec = request(t, f.handler, "POST", "/v1/auth/logout", nil, token)
	if rec.Code != 500 && rec.Code != 200 {
		t.Fatalf("repeat logout=%d", rec.Code)
	}
}
func TestAuthFailures(t *testing.T) {
	f := newAPI(t)
	rec := request(t, f.handler, "POST", "/v1/auth/login", map[string]string{"email": "planner@example.com", "password": "wrong"}, "")
	if rec.Code != 401 {
		t.Fatalf("bad login=%d", rec.Code)
	}
	rec = request(t, f.handler, "GET", "/v1/films", nil, "")
	if rec.Code != 401 {
		t.Fatalf("missing auth=%d", rec.Code)
	}
}

func TestDeactivateInvalidatesAllSessions(t *testing.T) {
	f := newAPI(t)
	device1 := loginHTTP(t, f.handler)
	device2 := loginHTTP(t, f.handler)
	if device1 == device2 {
		t.Fatal("expected distinct tokens per device")
	}
	if rec := request(t, f.handler, "GET", "/v1/films?limit=10", nil, device1); rec.Code != 200 {
		t.Fatalf("device1 films before deactivate=%d", rec.Code)
	}
	if rec := request(t, f.handler, "GET", "/v1/plans?limit=10", nil, device2); rec.Code != 200 {
		t.Fatalf("device2 plans before deactivate=%d", rec.Code)
	}
	rec := request(t, f.handler, "POST", "/v1/auth/deactivate", nil, device1)
	if rec.Code != 200 {
		t.Fatalf("deactivate=%d body=%s", rec.Code, rec.Body.String())
	}
	for i, tok := range []string{device1, device2} {
		if rec := request(t, f.handler, "GET", "/v1/films?limit=10", nil, tok); rec.Code != 401 {
			t.Fatalf("device%d films after deactivate=%d", i+1, rec.Code)
		}
		if rec := request(t, f.handler, "GET", "/v1/plans?limit=10", nil, tok); rec.Code != 401 {
			t.Fatalf("device%d plans after deactivate=%d", i+1, rec.Code)
		}
	}
	var unrevoked int
	if err := f.database.SQL.QueryRowContext(context.Background(), "SELECT COUNT(*) FROM sessions WHERE revoked_at IS NULL").Scan(&unrevoked); err != nil {
		t.Fatal(err)
	}
	if unrevoked != 0 {
		t.Fatalf("left %d sessions active in DB", unrevoked)
	}
}
func TestCreateFilmAndList(t *testing.T) {
	f := newAPI(t)
	token := loginHTTP(t, f.handler)
	rec := request(t, f.handler, "POST", "/v1/films", domain.CreateFilmInput{Title: "机器人总动员", OriginalTitle: "WALL-E", RuntimeMinutes: 98, Classification: "G"}, token)
	if rec.Code != 201 {
		t.Fatalf("create=%d body=%s", rec.Code, rec.Body.String())
	}
	rec = request(t, f.handler, "GET", "/v1/films?limit=10", nil, token)
	if rec.Code != 200 {
		t.Fatalf("list=%d", rec.Code)
	}
}
func TestPlannerRoleAndPlanValidation(t *testing.T) {
	f := newAPI(t)
	token := loginHTTP(t, f.handler)
	rec := request(t, f.handler, "POST", "/v1/plans", map[string]any{"film_id": "missing", "territory_id": "territory-cn", "partner_id": "partner-global", "target_date": "2026-08-30", "idempotency_key": "k", "windows": []any{}}, token)
	if rec.Code != 404 {
		t.Fatalf("missing film=%d", rec.Code)
	}
	rec = request(t, f.handler, "POST", "/v1/plans", map[string]any{"film_id": "missing"}, token)
	if rec.Code != 400 {
		t.Fatalf("validation=%d", rec.Code)
	}
}
func TestReviewerApprovalRequiresRole(t *testing.T) {
	f := newAPI(t)
	planner := loginHTTP(t, f.handler)
	rec := request(t, f.handler, "POST", "/v1/plans/none/approve", map[string]any{"version": 1, "approve": true}, planner)
	if rec.Code != 403 {
		t.Fatalf("planner approve=%d", rec.Code)
	}
}
func TestMethodAndNotFound(t *testing.T) {
	f := newAPI(t)
	rec := request(t, f.handler, "PUT", "/healthz", nil, "")
	if rec.Code != 405 {
		t.Fatalf("method=%d", rec.Code)
	}
	token := loginHTTP(t, f.handler)
	rec = request(t, f.handler, "GET", "/v1/plans/nope", nil, token)
	if rec.Code != 404 {
		t.Fatalf("not found=%d", rec.Code)
	}
}
func TestMetricsShape(t *testing.T) {
	f := newAPI(t)
	_ = loginHTTP(t, f.handler)
	rec := request(t, f.handler, "GET", "/v1/metrics", nil, "")
	if rec.Code != 200 {
		t.Fatal(rec.Code)
	}
	var out map[string]any
	if err := json.Unmarshal(rec.Body.Bytes(), &out); err != nil {
		t.Fatal(err)
	}
	if _, ok := out["requests"]; !ok {
		t.Fatal(out)
	}
}
