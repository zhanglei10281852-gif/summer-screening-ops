package httpapi

import (
	"context"
	"encoding/json"
	"errors"
	"github.com/zhanglei10281852-gif/summer-screening-ops/internal/domain"
	"github.com/zhanglei10281852-gif/summer-screening-ops/internal/metrics"
	"github.com/zhanglei10281852-gif/summer-screening-ops/internal/middleware"
	"github.com/zhanglei10281852-gif/summer-screening-ops/internal/service"
	"log/slog"
	"net/http"
	"strconv"
	"strings"
	"time"
)

type Server struct {
	Auth    service.AuthService
	Films   service.FilmService
	Plans   service.PlanService
	Metrics *metrics.Registry
	Logger  *slog.Logger
	Ready   func(context.Context) error
}

func (s *Server) Handler() http.Handler {
	mux := http.NewServeMux()
	mux.HandleFunc("/healthz", s.health)
	mux.HandleFunc("/readyz", s.ready)
	mux.HandleFunc("/v1/auth/login", s.login)
	mux.HandleFunc("/v1/auth/logout", s.logout)
	mux.HandleFunc("/v1/auth/deactivate", s.deactivate)
	mux.HandleFunc("/v1/films", s.films)
	mux.HandleFunc("/v1/plans", s.plans)
	mux.HandleFunc("/v1/plans/", s.planAction)
	mux.HandleFunc("/v1/metrics", s.metrics)
	return middleware.RequestID(mux, s.Metrics)
}
func (s *Server) health(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		writeError(w, http.StatusMethodNotAllowed, errors.New("method not allowed"))
		return
	}
	writeJSON(w, 200, map[string]any{"status": "ok", "time": time.Now().UTC()})
}
func (s *Server) ready(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		writeError(w, http.StatusMethodNotAllowed, errors.New("method not allowed"))
		return
	}
	if err := s.Ready(r.Context()); err != nil {
		writeError(w, 503, err)
		return
	}
	writeJSON(w, 200, map[string]string{"status": "ready"})
}
func (s *Server) login(w http.ResponseWriter, r *http.Request) {
	if r.Method != "POST" {
		writeError(w, 405, errors.New("method not allowed"))
		return
	}
	var in struct{ Email, Password string }
	if !decode(r, &in) {
		writeError(w, 400, domain.ErrValidation)
		return
	}
	res, err := s.Auth.Login(r.Context(), in.Email, in.Password)
	if err != nil {
		writeError(w, 401, domain.ErrUnauthorized)
		return
	}
	writeJSON(w, 200, map[string]any{"token": res.Token, "expires_at": res.ExpiresAt, "user": res.User})
}
func (s *Server) logout(w http.ResponseWriter, r *http.Request) {
	if r.Method != "POST" {
		writeError(w, 405, errors.New("method not allowed"))
		return
	}
	token := bearer(r)
	if token == "" {
		writeError(w, 401, domain.ErrUnauthorized)
		return
	}
	if err := s.Auth.Logout(r.Context(), token); err != nil {
		writeError(w, 500, err)
		return
	}
	writeJSON(w, 200, map[string]string{"status": "revoked"})
}
func (s *Server) deactivate(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		writeError(w, http.StatusMethodNotAllowed, errors.New("method not allowed"))
		return
	}
	u, ok := s.require(r, w, "")
	if !ok {
		return
	}
	result, err := s.Auth.Deactivate(r.Context(), u.ID)
	if err != nil {
		writeError(w, http.StatusInternalServerError, err)
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"status": "deactivated", "revoked_sessions": result.RevokedSessions})
}
func (s *Server) films(w http.ResponseWriter, r *http.Request) {
	if r.Method == "GET" {
		u, ok := s.require(r, w, "")
		if !ok {
			return
		}
		_ = u
		limit, _ := strconv.Atoi(r.URL.Query().Get("limit"))
		offset, _ := strconv.Atoi(r.URL.Query().Get("offset"))
		items, err := s.Films.List(r.Context(), limit, offset)
		if err != nil {
			writeError(w, 500, err)
			return
		}
		writeJSON(w, 200, map[string]any{"items": items, "limit": limit, "offset": offset})
		return
	}
	if r.Method != "POST" {
		writeError(w, 405, errors.New("method not allowed"))
		return
	}
	u, ok := s.require(r, w, "planner")
	if !ok {
		return
	}
	var in domain.CreateFilmInput
	if !decode(r, &in) {
		writeError(w, 400, domain.ErrValidation)
		return
	}
	f, err := s.Films.Create(r.Context(), u.ID, in)
	if err != nil {
		writeError(w, statusFor(err), err)
		return
	}
	writeJSON(w, 201, f)
}
func (s *Server) plans(w http.ResponseWriter, r *http.Request) {
	if r.Method == "GET" {
		if _, ok := s.require(r, w, ""); !ok {
			return
		}
		limit, _ := strconv.Atoi(r.URL.Query().Get("limit"))
		offset, _ := strconv.Atoi(r.URL.Query().Get("offset"))
		items, err := s.Plans.List(r.Context(), r.URL.Query().Get("status"), limit, offset)
		if err != nil {
			writeError(w, 500, err)
			return
		}
		writeJSON(w, 200, map[string]any{"items": items})
		return
	}
	if r.Method != "POST" {
		writeError(w, 405, errors.New("method not allowed"))
		return
	}
	u, ok := s.require(r, w, "planner")
	if !ok {
		return
	}
	var in domain.CreatePlanInput
	if !decode(r, &in) {
		writeError(w, 400, domain.ErrValidation)
		return
	}
	p, err := s.Plans.Create(r.Context(), u.ID, middleware.GetRequestID(r.Context()), in)
	if err != nil {
		writeError(w, statusFor(err), err)
		return
	}
	writeJSON(w, 201, p)
}
func (s *Server) planAction(w http.ResponseWriter, r *http.Request) {
	parts := strings.Split(strings.Trim(strings.TrimPrefix(r.URL.Path, "/v1/plans/"), "/"), "/")
	if len(parts) == 0 || parts[0] == "" {
		writeError(w, 404, domain.ErrNotFound)
		return
	}
	id := parts[0]
	if len(parts) == 1 && r.Method == "GET" {
		if _, ok := s.require(r, w, ""); !ok {
			return
		}
		p, err := s.Plans.Get(r.Context(), id)
		if err != nil {
			writeError(w, statusFor(err), err)
			return
		}
		writeJSON(w, 200, p)
		return
	}
	if len(parts) != 2 || r.Method != "POST" {
		writeError(w, 405, errors.New("method not allowed"))
		return
	}
	action := parts[1]
	var body struct {
		Version int  `json:"version"`
		Approve bool `json:"approve"`
	}
	if !decode(r, &body) {
		writeError(w, 400, domain.ErrValidation)
		return
	}
	switch action {
	case "submit":
		u, ok := s.require(r, w, "planner")
		if !ok {
			return
		}
		p, err := s.Plans.Submit(r.Context(), u.ID, middleware.GetRequestID(r.Context()), id, body.Version)
		if err != nil {
			writeError(w, statusFor(err), err)
			return
		}
		writeJSON(w, 200, p)
	case "approve":
		u, ok := s.require(r, w, "reviewer")
		if !ok {
			return
		}
		p, err := s.Plans.Approve(r.Context(), u.ID, middleware.GetRequestID(r.Context()), id, body.Version, body.Approve)
		if err != nil {
			writeError(w, statusFor(err), err)
			return
		}
		writeJSON(w, 200, p)
	default:
		writeError(w, 404, domain.ErrNotFound)
	}
}
func (s *Server) metrics(w http.ResponseWriter, r *http.Request) {
	writeJSON(w, 200, s.Metrics.Snapshot())
}
func (s *Server) require(r *http.Request, w http.ResponseWriter, role string) (domain.User, bool) {
	token := bearer(r)
	if token == "" {
		writeError(w, 401, domain.ErrUnauthorized)
		return domain.User{}, false
	}
	u, err := s.Auth.Authenticate(r.Context(), token)
	if err != nil {
		writeError(w, 401, err)
		return domain.User{}, false
	}
	if role != "" && string(u.Role) != role {
		writeError(w, 403, domain.ErrForbidden)
		return domain.User{}, false
	}
	return u, true
}
func bearer(r *http.Request) string {
	value := r.Header.Get("Authorization")
	if !strings.HasPrefix(value, "Bearer ") {
		return ""
	}
	return strings.TrimSpace(strings.TrimPrefix(value, "Bearer "))
}
func decode(r *http.Request, v any) bool {
	defer r.Body.Close()
	dec := json.NewDecoder(r.Body)
	dec.DisallowUnknownFields()
	return dec.Decode(v) == nil
}
func writeJSON(w http.ResponseWriter, status int, v any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(v)
}
func writeError(w http.ResponseWriter, status int, err error) {
	code := "internal_error"
	switch {
	case errors.Is(err, domain.ErrValidation):
		code = "validation_error"
	case errors.Is(err, domain.ErrUnauthorized), errors.Is(err, domain.ErrExpired):
		code = "unauthorized"
	case errors.Is(err, domain.ErrForbidden):
		code = "forbidden"
	case errors.Is(err, domain.ErrConflict):
		code = "conflict"
	case errors.Is(err, domain.ErrNotFound):
		code = "not_found"
	case errors.Is(err, domain.ErrInvalidState):
		code = "invalid_state"
	}
	writeJSON(w, status, map[string]string{"code": code, "message": err.Error()})
}
func statusFor(err error) int {
	switch {
	case errors.Is(err, domain.ErrValidation):
		return 400
	case errors.Is(err, domain.ErrNotFound):
		return 404
	case errors.Is(err, domain.ErrForbidden):
		return 403
	case errors.Is(err, domain.ErrConflict):
		return 409
	case errors.Is(err, domain.ErrInvalidState):
		return 409
	}
	return 500
}
