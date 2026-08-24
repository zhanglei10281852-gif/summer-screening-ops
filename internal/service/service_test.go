package service

import (
	"context"
	"errors"
	"github.com/zhanglei10281852-gif/summer-screening-ops/internal/db"
	"github.com/zhanglei10281852-gif/summer-screening-ops/internal/domain"
	"github.com/zhanglei10281852-gif/summer-screening-ops/internal/identity"
	"github.com/zhanglei10281852-gif/summer-screening-ops/internal/repository"
	"path/filepath"
	"testing"
	"time"
)

type services struct {
	ctx   context.Context
	auth  AuthService
	films FilmService
	plans PlanService
}

func setup(t *testing.T) services {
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
	filmRepo := repository.FilmRepo{DB: database.SQL}
	planRepo := repository.PlanRepo{DB: database.SQL}
	return services{ctx, AuthService{Users: users, Sessions: sessions, SessionTTL: time.Hour}, FilmService{Films: filmRepo}, PlanService{Plans: planRepo, Films: filmRepo}}
}
func createFilm(t *testing.T, s services) domain.Film {
	t.Helper()
	f, err := s.films.Create(s.ctx, "user-planner", domain.CreateFilmInput{Title: "蜘蛛侠：崭新之日", OriginalTitle: "Spider-Man", Classification: "PG-13", RuntimeMinutes: 130})
	if err != nil {
		t.Fatal(err)
	}
	return f
}
func createPlan(t *testing.T, s services, film domain.Film) domain.ReleasePlan {
	t.Helper()
	start := time.Now().UTC().Add(24 * time.Hour).Truncate(time.Second)
	p, err := s.plans.Create(s.ctx, "user-planner", "request-1", domain.CreatePlanInput{FilmID: film.ID, TerritoryID: "territory-cn", PartnerID: "partner-global", TargetDate: time.Now().UTC().Format("2006-01-02"), Notes: "提前发行协调", IdempotencyKey: "idem-1", Windows: []domain.WindowInput{{Channel: domain.ChannelCinema, StartsAt: start.Format(time.RFC3339), EndsAt: start.Add(7 * 24 * time.Hour).Format(time.RFC3339), Capacity: 200}}})
	if err != nil {
		t.Fatal(err)
	}
	return p
}

func TestAuthLoginLogoutAndExpiry(t *testing.T) {
	s := setup(t)
	res, err := s.auth.Login(s.ctx, "planner@example.com", "summer-pass")
	if err != nil {
		t.Fatal(err)
	}
	if res.Token == "" || res.User.Role != domain.RolePlanner {
		t.Fatalf("res=%+v", res)
	}
	u, err := s.auth.Authenticate(s.ctx, res.Token)
	if err != nil || u.ID != "user-planner" {
		t.Fatalf("u=%+v err=%v", u, err)
	}
	if err := s.auth.Logout(s.ctx, res.Token); err != nil {
		t.Fatal(err)
	}
	if _, err := s.auth.Authenticate(s.ctx, res.Token); !errors.Is(err, domain.ErrUnauthorized) {
		t.Fatalf("err=%v", err)
	}
	if _, err := s.auth.Login(s.ctx, "planner@example.com", "bad"); !errors.Is(err, domain.ErrUnauthorized) {
		t.Fatalf("bad password err=%v", err)
	}
}
func TestFilmValidation(t *testing.T) {
	s := setup(t)
	cases := []domain.CreateFilmInput{{}, {Title: "a", OriginalTitle: "b", RuntimeMinutes: 1}, {Title: "a", OriginalTitle: "b", RuntimeMinutes: 500}}
	for _, in := range cases {
		if _, err := s.films.Create(s.ctx, "user-planner", in); !errors.Is(err, domain.ErrValidation) {
			t.Fatalf("input=%+v err=%v", in, err)
		}
	}
}
func TestFilmListPagination(t *testing.T) {
	s := setup(t)
	for i := 0; i < 5; i++ {
		_, err := s.films.Create(s.ctx, "user-planner", domain.CreateFilmInput{Title: "Film", OriginalTitle: "Original", RuntimeMinutes: 100})
		if err != nil {
			t.Fatal(err)
		}
	}
	items, err := s.films.List(s.ctx, 2, 1)
	if err != nil || len(items) != 2 {
		t.Fatalf("items=%d err=%v", len(items), err)
	}
}
func TestPlanCreateValidatesFilmAndWindow(t *testing.T) {
	s := setup(t)
	if _, err := s.plans.Create(s.ctx, "user-planner", "r", domain.CreatePlanInput{FilmID: "missing", TerritoryID: "territory-cn", PartnerID: "partner-global", TargetDate: "2026-08-24", IdempotencyKey: "x"}); !errors.Is(err, domain.ErrNotFound) {
		t.Fatalf("missing film err=%v", err)
	}
	film := createFilm(t, s)
	_, err := s.plans.Create(s.ctx, "user-planner", "r", domain.CreatePlanInput{FilmID: film.ID, TerritoryID: "territory-cn", PartnerID: "partner-global", TargetDate: "bad", IdempotencyKey: "x"})
	if !errors.Is(err, domain.ErrValidation) {
		t.Fatalf("bad date err=%v", err)
	}
}
func TestPlanLifecycleRoles(t *testing.T) {
	s := setup(t)
	film := createFilm(t, s)
	p := createPlan(t, s, film)
	if p.Status != domain.PlanDraft || len(p.Windows) != 1 {
		t.Fatalf("plan=%+v", p)
	}
	if _, err := s.plans.Submit(s.ctx, "user-reviewer", "r", p.ID, 1); !errors.Is(err, domain.ErrForbidden) {
		t.Fatalf("wrong creator err=%v", err)
	}
	submitted, err := s.plans.Submit(s.ctx, "user-planner", "r", p.ID, 1)
	if err != nil || submitted.Status != domain.PlanSubmitted {
		t.Fatalf("submitted=%+v err=%v", submitted, err)
	}
	approved, err := s.plans.Approve(s.ctx, "user-reviewer", "r", p.ID, 2, true)
	if err != nil || approved.Status != domain.PlanApproved {
		t.Fatalf("approved=%+v err=%v", approved, err)
	}
}
func TestPlanRejectAndInvalidTransitions(t *testing.T) {
	s := setup(t)
	film := createFilm(t, s)
	p := createPlan(t, s, film)
	if _, err := s.plans.Approve(s.ctx, "user-reviewer", "r", p.ID, 1, true); !errors.Is(err, domain.ErrInvalidState) {
		t.Fatalf("draft approval err=%v", err)
	}
	_, err := s.plans.Submit(s.ctx, "user-planner", "r", p.ID, 1)
	if err != nil {
		t.Fatal(err)
	}
	rejected, err := s.plans.Approve(s.ctx, "user-reviewer", "r", p.ID, 2, false)
	if err != nil || rejected.Status != domain.PlanRejected {
		t.Fatalf("rejected=%+v err=%v", rejected, err)
	}
	if _, err := s.plans.Approve(s.ctx, "user-reviewer", "r", p.ID, 3, true); !errors.Is(err, domain.ErrInvalidState) {
		t.Fatalf("rejected approval err=%v", err)
	}
}
func TestPlanGetIncludesWindows(t *testing.T) {
	s := setup(t)
	film := createFilm(t, s)
	p := createPlan(t, s, film)
	got, err := s.plans.Get(s.ctx, p.ID)
	if err != nil || len(got.Windows) != 1 {
		t.Fatalf("got=%+v err=%v", got, err)
	}
}
func TestPlanListStatusAndBounds(t *testing.T) {
	s := setup(t)
	film := createFilm(t, s)
	_ = createPlan(t, s, film)
	items, err := s.plans.List(s.ctx, "draft", 0, 0)
	if err != nil || len(items) != 1 {
		t.Fatalf("items=%d err=%v", len(items), err)
	}
}
func TestContextCancellationPropagates(t *testing.T) {
	s := setup(t)
	ctx, cancel := context.WithCancel(s.ctx)
	cancel()
	if _, err := s.films.List(ctx, 10, 0); err == nil {
		t.Fatal("cancelled context succeeded")
	}
}

func TestDeactivateRevokesAllSessions(t *testing.T) {
	s := setup(t)
	device1, err := s.auth.Login(s.ctx, "planner@example.com", "summer-pass")
	if err != nil {
		t.Fatal(err)
	}
	device2, err := s.auth.Login(s.ctx, "planner@example.com", "summer-pass")
	if err != nil {
		t.Fatal(err)
	}
	if device1.Token == device2.Token {
		t.Fatal("expected distinct tokens per device")
	}
	if _, err := s.auth.Authenticate(s.ctx, device1.Token); err != nil {
		t.Fatalf("device1 token invalid before deactivate: %v", err)
	}
	result, err := s.auth.Deactivate(s.ctx, device1.User.ID)
	if err != nil {
		t.Fatal(err)
	}
	if result.RevokedSessions != 2 {
		t.Fatalf("revoked=%d want 2", result.RevokedSessions)
	}
	for _, tok := range []string{device1.Token, device2.Token} {
		if _, err := s.auth.Authenticate(s.ctx, tok); !errors.Is(err, domain.ErrUnauthorized) {
			t.Fatalf("stale token still valid: %v", err)
		}
	}
	u, err := s.auth.Users.FindByID(s.ctx, device1.User.ID)
	if err != nil || u.Active {
		t.Fatalf("user still active: u=%+v err=%v", u, err)
	}
	if _, err := s.auth.Login(s.ctx, "planner@example.com", "summer-pass"); !errors.Is(err, domain.ErrUnauthorized) {
		t.Fatalf("deactivated user can still login: %v", err)
	}
}

func TestDeactivateLeavesNoPartialState(t *testing.T) {
	s := setup(t)
	if _, err := s.auth.Login(s.ctx, "planner@example.com", "summer-pass"); err != nil {
		t.Fatal(err)
	}
	device1, err := s.auth.Login(s.ctx, "planner@example.com", "summer-pass")
	if err != nil {
		t.Fatal(err)
	}
	if _, err := s.auth.Deactivate(s.ctx, device1.User.ID); err != nil {
		t.Fatal(err)
	}
	var (
		active    int
		revoked   int
		unrevoked int
	)
	_ = s.auth.Users.DB.QueryRowContext(s.ctx, "SELECT active FROM users WHERE id=?", device1.User.ID).Scan(&active)
	_ = s.auth.Users.DB.QueryRowContext(s.ctx, "SELECT COUNT(*) FROM sessions WHERE user_id=? AND revoked_at IS NOT NULL", device1.User.ID).Scan(&revoked)
	_ = s.auth.Users.DB.QueryRowContext(s.ctx, "SELECT COUNT(*) FROM sessions WHERE user_id=? AND revoked_at IS NULL", device1.User.ID).Scan(&unrevoked)
	if active != 0 {
		t.Fatalf("user not marked inactive: active=%d", active)
	}
	if revoked != 2 {
		t.Fatalf("revoked sessions=%d want 2", revoked)
	}
	if unrevoked != 0 {
		t.Fatalf("left %d sessions still active", unrevoked)
	}
}
