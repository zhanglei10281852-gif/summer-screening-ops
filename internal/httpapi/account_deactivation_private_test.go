package httpapi

import (
	"encoding/json"
	"net/http"
	"testing"
)

func loginToken(t *testing.T, fixture apiFixture) string {
	t.Helper()
	recorder := request(t, fixture.handler, http.MethodPost, "/v1/auth/login",
		map[string]string{"email": "planner@example.com", "password": "summer-pass"}, "")
	if recorder.Code != http.StatusOK {
		t.Fatalf("login status=%d body=%s", recorder.Code, recorder.Body.String())
	}
	var body struct {
		Token string `json:"token"`
	}
	if err := json.Unmarshal(recorder.Body.Bytes(), &body); err != nil {
		t.Fatal(err)
	}
	return body.Token
}

func TestAccountDeactivationRevokesAllSessions(t *testing.T) {
	fixture := newAPI(t)
	firstToken := loginToken(t, fixture)
	secondToken := loginToken(t, fixture)
	deactivated := request(t, fixture.handler, http.MethodPost, "/v1/auth/deactivate", nil, firstToken)
	firstAccess := request(t, fixture.handler, http.MethodGet, "/v1/films", nil, firstToken)
	secondAccess := request(t, fixture.handler, http.MethodGet, "/v1/films", nil, secondToken)
	var inactive, activeSessions int
	if err := fixture.database.SQL.QueryRow("SELECT COUNT(*) FROM users WHERE id='user-planner' AND active=0").Scan(&inactive); err != nil {
		t.Fatal(err)
	}
	if err := fixture.database.SQL.QueryRow("SELECT COUNT(*) FROM sessions WHERE user_id='user-planner' AND revoked_at IS NULL").Scan(&activeSessions); err != nil {
		t.Fatal(err)
	}
	if deactivated.Code != http.StatusOK || firstAccess.Code != http.StatusUnauthorized ||
		secondAccess.Code != http.StatusUnauthorized || inactive != 1 || activeSessions != 0 {
		t.Fatalf("deactivate=%d first=%d second=%d inactive=%d active_sessions=%d",
			deactivated.Code, firstAccess.Code, secondAccess.Code, inactive, activeSessions)
	}
}
