package repository

import (
	"testing"

	"github.com/zhanglei10281852-gif/summer-screening-ops/internal/domain"
)

func TestSubmitAuditFailureRollsBackPlanState(t *testing.T) {
	f := newFixture(t)
	plan := samplePlan(t, f)
	_, err := f.database.SQL.ExecContext(f.ctx, `
		CREATE TRIGGER reject_submit_audit
		BEFORE INSERT ON audit_events
		WHEN NEW.action = 'submitted'
		BEGIN
			SELECT RAISE(ABORT, 'audit storage unavailable');
		END`)
	if err != nil {
		t.Fatal(err)
	}

	_, transitionErr := f.plans.Transition(
		f.ctx,
		plan.ID,
		domain.PlanDraft,
		domain.PlanSubmitted,
		"user-planner",
		plan.Version,
		"request-submit-audit-failure",
	)
	var status string
	var version int
	var reviewer string
	if err := f.database.SQL.QueryRowContext(f.ctx, `
		SELECT status, version, COALESCE(reviewed_by, '')
		FROM release_plans WHERE id = ?`, plan.ID).Scan(&status, &version, &reviewer); err != nil {
		t.Fatal(err)
	}
	if transitionErr == nil || status != string(domain.PlanDraft) || version != plan.Version || reviewer != "" {
		t.Fatalf("transition error=%v status=%s version=%d reviewer=%q", transitionErr, status, version, reviewer)
	}
}
