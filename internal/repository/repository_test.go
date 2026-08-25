package repository

import (
	"context"
	"errors"
	"github.com/zhanglei10281852-gif/summer-screening-ops/internal/db"
	"github.com/zhanglei10281852-gif/summer-screening-ops/internal/domain"
	"github.com/zhanglei10281852-gif/summer-screening-ops/internal/identity"
	"path/filepath"
	"testing"
	"time"
)

type fixture struct {
	ctx      context.Context
	database *db.Database
	users    UserRepo
	sessions SessionRepo
	films    FilmRepo
	plans    PlanRepo
	jobs     JobRepo
}

func newFixture(t *testing.T) fixture {
	t.Helper()
	ctx := context.Background()
	database, err := db.Open(ctx, filepath.Join(t.TempDir(), "db.sqlite"))
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { database.Close() })
	users := UserRepo{database.SQL}
	if err := users.EnsureDefaults(ctx, identity.HashPassword("pass")); err != nil {
		t.Fatal(err)
	}
	return fixture{ctx, database, users, SessionRepo{database.SQL}, FilmRepo{database.SQL}, PlanRepo{database.SQL}, JobRepo{database.SQL}}
}
func sampleFilm(t *testing.T, f fixture) domain.Film {
	t.Helper()
	now := time.Now().UTC()
	film := domain.Film{ID: "film-test", Title: "奥德赛", OriginalTitle: "The Odyssey", RuntimeMinutes: 140, Classification: "PG-13", Status: "draft", CreatedBy: "user-planner", CreatedAt: now, UpdatedAt: now}
	if err := f.films.Create(f.ctx, film); err != nil {
		t.Fatal(err)
	}
	return film
}
func samplePlan(t *testing.T, f fixture) domain.ReleasePlan {
	t.Helper()
	sampleFilm(t, f)
	now := time.Now().UTC()
	p := domain.ReleasePlan{ID: "plan-test", FilmID: "film-test", TerritoryID: "territory-cn", PartnerID: "partner-global", Status: domain.PlanDraft, TargetDate: now, Notes: "summer release", Version: 1, IdempotencyKey: "key-test", CreatedBy: "user-planner", CreatedAt: now, UpdatedAt: now, Windows: []domain.Window{{ID: "window-test", PlanID: "plan-test", Channel: domain.ChannelCinema, StartsAt: now.Add(24 * time.Hour), EndsAt: now.Add(48 * time.Hour), Capacity: 100, State: "reserved", CreatedAt: now}}}
	if err := f.plans.CreateWithRelations(f.ctx, p, "user-planner", "req"); err != nil {
		t.Fatal(err)
	}
	return p
}

func TestUserDefaultsAndLookup(t *testing.T) {
	f := newFixture(t)
	u, hash, err := f.users.FindByEmail(f.ctx, "planner@example.com")
	if err != nil {
		t.Fatal(err)
	}
	if u.Role != domain.RolePlanner || hash == "" {
		t.Fatalf("user=%+v hash=%q", u, hash)
	}
	if _, _, err := f.users.FindByEmail(f.ctx, "missing@example.com"); !errors.Is(err, domain.ErrNotFound) {
		t.Fatalf("err=%v", err)
	}
}
func TestSessionLifecycle(t *testing.T) {
	f := newFixture(t)
	token := identity.TokenHash("token")
	expires := time.Now().Add(time.Hour)
	if err := f.sessions.Create(f.ctx, "s1", "user-planner", token, expires); err != nil {
		t.Fatal(err)
	}
	s, err := f.sessions.Resolve(f.ctx, token, time.Now())
	if err != nil || s.UserID != "user-planner" {
		t.Fatalf("session=%+v err=%v", s, err)
	}
	if err := f.sessions.Revoke(f.ctx, token, time.Now()); err != nil {
		t.Fatal(err)
	}
	if _, err := f.sessions.Resolve(f.ctx, token, time.Now()); !errors.Is(err, domain.ErrUnauthorized) {
		t.Fatalf("revoked err=%v", err)
	}
}
func TestExpiredSession(t *testing.T) {
	f := newFixture(t)
	token := identity.TokenHash("expired")
	if err := f.sessions.Create(f.ctx, "s2", "user-planner", token, time.Now().Add(-time.Minute)); err != nil {
		t.Fatal(err)
	}
	if _, err := f.sessions.Resolve(f.ctx, token, time.Now()); !errors.Is(err, domain.ErrExpired) {
		t.Fatalf("err=%v", err)
	}
}
func TestFilmCreateGetList(t *testing.T) {
	f := newFixture(t)
	sampleFilm(t, f)
	got, err := f.films.Get(f.ctx, "film-test")
	if err != nil || got.Title != "奥德赛" {
		t.Fatalf("got=%+v err=%v", got, err)
	}
	items, err := f.films.List(f.ctx, 10, 0)
	if err != nil || len(items) != 1 {
		t.Fatalf("items=%d err=%v", len(items), err)
	}
}
func TestPlanTransactionCreatesRelations(t *testing.T) {
	f := newFixture(t)
	p := samplePlan(t, f)
	got, err := f.plans.Get(f.ctx, p.ID)
	if err != nil {
		t.Fatal(err)
	}
	if got.Status != domain.PlanDraft || got.Version != 1 {
		t.Fatalf("plan=%+v", got)
	}
	windows, err := f.plans.Windows(f.ctx, p.ID)
	if err != nil || len(windows) != 1 {
		t.Fatalf("windows=%d err=%v", len(windows), err)
	}
	var audits, jobs int
	_ = f.database.SQL.QueryRowContext(f.ctx, "SELECT COUNT(*) FROM audit_events WHERE entity_id=?", p.ID).Scan(&audits)
	_ = f.database.SQL.QueryRowContext(f.ctx, "SELECT COUNT(*) FROM outbox_jobs WHERE kind='plan.created'").Scan(&jobs)
	if audits != 1 || jobs != 1 {
		t.Fatalf("audits=%d jobs=%d", audits, jobs)
	}
}
func TestPlanTransitionAndOptimisticConflict(t *testing.T) {
	f := newFixture(t)
	p := samplePlan(t, f)
	submitted, err := f.plans.Transition(f.ctx, p.ID, domain.PlanDraft, domain.PlanSubmitted, "user-planner", 1, "req-1")
	if err != nil || submitted.Status != domain.PlanSubmitted || submitted.Version != 2 {
		t.Fatalf("submitted=%+v err=%v", submitted, err)
	}
	if _, err := f.plans.Transition(f.ctx, p.ID, domain.PlanSubmitted, domain.PlanApproved, "user-reviewer", 1, "req-2"); !errors.Is(err, domain.ErrConflict) {
		t.Fatalf("expected conflict, got %v", err)
	}
	approved, err := f.plans.Transition(f.ctx, p.ID, domain.PlanSubmitted, domain.PlanApproved, "user-reviewer", 2, "req-3")
	if err != nil || approved.Status != domain.PlanApproved {
		t.Fatalf("approved=%+v err=%v", approved, err)
	}
}

// TestPlanTransitionAuditFailureRollsBackPlan guards the failure path in which the
// audit store rejects the write after the plan UPDATE. The plan status, version and
// reviewed_by must all remain at their pre-submission state so a later submission is
// not silently advanced past the audit boundary.
func TestPlanTransitionAuditFailureRollsBackPlan(t *testing.T) {
	f := newFixture(t)
	p := samplePlan(t, f)

	// Drop the audit_events table so the audit INSERT inside Transition fails while
	// the plan UPDATE would otherwise succeed. This reproduces the reported path:
	// audit storage rejects the write, but the plan was already advanced.
	if _, err := f.database.SQL.ExecContext(f.ctx, "DROP TABLE audit_events"); err != nil {
		t.Fatal(err)
	}

	if _, err := f.plans.Transition(f.ctx, p.ID, domain.PlanDraft, domain.PlanSubmitted, "user-planner", 1, "req-1"); err == nil {
		t.Fatal("expected audit failure to surface as error")
	}

	got, err := f.plans.Get(f.ctx, p.ID)
	if err != nil {
		t.Fatal(err)
	}
	if got.Status != domain.PlanDraft || got.Version != 1 || got.ReviewedBy != "" {
		t.Fatalf("plan mutated despite audit failure: %+v", got)
	}
}
func TestPlanListFilter(t *testing.T) {
	f := newFixture(t)
	samplePlan(t, f)
	items, err := f.plans.List(f.ctx, "draft", 20, 0)
	if err != nil || len(items) != 1 {
		t.Fatalf("items=%d err=%v", len(items), err)
	}
	items, err = f.plans.List(f.ctx, "approved", 20, 0)
	if err != nil || len(items) != 0 {
		t.Fatalf("approved=%d err=%v", len(items), err)
	}
}
func TestPlanUniqueIdempotency(t *testing.T) {
	f := newFixture(t)
	p := samplePlan(t, f)
	p.ID = "plan-other"
	err := f.plans.CreateWithRelations(f.ctx, p, "user-planner", "req-2")
	if err == nil {
		t.Fatal("duplicate idempotency accepted")
	}
}
func TestJobClaimComplete(t *testing.T) {
	f := newFixture(t)
	samplePlan(t, f)
	job, err := f.jobs.Claim(f.ctx, time.Now().Add(time.Minute), time.Minute)
	if err != nil {
		t.Fatal(err)
	}
	if job.Status != "processing" || job.Attempts != 1 {
		t.Fatalf("job=%+v", job)
	}
	if err := f.jobs.Complete(f.ctx, job.ID); err != nil {
		t.Fatal(err)
	}
	var status string
	if err := f.database.SQL.QueryRowContext(f.ctx, "SELECT status FROM outbox_jobs WHERE id=?", job.ID).Scan(&status); err != nil {
		t.Fatal(err)
	}
	if status != "done" {
		t.Fatalf("status=%s", status)
	}
}
func TestJobRetryAndPermanentFailure(t *testing.T) {
	f := newFixture(t)
	samplePlan(t, f)
	job, err := f.jobs.Claim(f.ctx, time.Now().Add(time.Minute), time.Minute)
	if err != nil {
		t.Fatal(err)
	}
	if err := f.jobs.Fail(f.ctx, job.ID, "temporary", time.Now().Add(time.Minute), false); err != nil {
		t.Fatal(err)
	}
	var status string
	_ = f.database.SQL.QueryRowContext(f.ctx, "SELECT status FROM outbox_jobs WHERE id=?", job.ID).Scan(&status)
	if status != "pending" {
		t.Fatal(status)
	}
	if err := f.jobs.Fail(f.ctx, job.ID, "permanent", time.Now(), true); err != nil {
		t.Fatal(err)
	}
	_ = f.database.SQL.QueryRowContext(f.ctx, "SELECT status FROM outbox_jobs WHERE id=?", job.ID).Scan(&status)
	if status != "failed" {
		t.Fatal(status)
	}
}
func TestJobList(t *testing.T) {
	f := newFixture(t)
	samplePlan(t, f)
	items, err := f.jobs.List(f.ctx, 10)
	if err != nil || len(items) != 1 {
		t.Fatalf("items=%d err=%v", len(items), err)
	}
}
