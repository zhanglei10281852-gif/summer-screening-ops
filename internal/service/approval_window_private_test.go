package service

import (
	"errors"
	"testing"

	"github.com/zhanglei10281852-gif/summer-screening-ops/internal/domain"
)

func TestApprovalWithCancelledWindowPreservesSubmittedPlan(t *testing.T) {
	s := setup(t)
	film := createFilm(t, s)
	plan := createPlan(t, s, film)
	submitted, err := s.plans.Submit(s.ctx, "user-planner", "request-submit", plan.ID, plan.Version)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := s.plans.Plans.DB.ExecContext(s.ctx,
		"UPDATE release_windows SET state='cancelled' WHERE plan_id=?", plan.ID); err != nil {
		t.Fatal(err)
	}

	_, approvalErr := s.plans.Approve(
		s.ctx,
		"user-reviewer",
		"request-invalid-window-approval",
		plan.ID,
		submitted.Version,
		true,
	)
	stored, err := s.plans.Get(s.ctx, plan.ID)
	if err != nil {
		t.Fatal(err)
	}
	if !errors.Is(approvalErr, domain.ErrInvalidState) ||
		stored.Status != domain.PlanSubmitted ||
		stored.Version != submitted.Version ||
		stored.ReviewedBy != submitted.ReviewedBy {
		t.Fatalf("approval error=%v status=%s version=%d reviewer=%q", approvalErr, stored.Status, stored.Version, stored.ReviewedBy)
	}

	if _, err := s.plans.Plans.DB.ExecContext(s.ctx,
		"UPDATE release_windows SET state='reserved' WHERE plan_id=?", plan.ID); err != nil {
		t.Fatal(err)
	}
	approved, err := s.plans.Approve(
		s.ctx,
		"user-reviewer",
		"request-valid-window-approval",
		plan.ID,
		stored.Version,
		true,
	)
	if err != nil || approved.Status != domain.PlanApproved || approved.Version != stored.Version+1 {
		t.Fatalf("valid approval=%+v error=%v", approved, err)
	}
}
