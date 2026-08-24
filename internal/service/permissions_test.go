package service

import (
	"errors"
	"github.com/zhanglei10281852-gif/summer-screening-ops/internal/domain"
	"testing"
)

func TestPermissions(t *testing.T) {
	if err := requireRole(domain.RolePlanner, domain.RolePlanner); err != nil {
		t.Fatal(err)
	}
	if !errors.Is(requireRole(domain.RolePlanner, domain.RoleReviewer), domain.ErrForbidden) {
		t.Fatal("forbidden role accepted")
	}
	if !allowedForPlan(domain.RolePlanner, domain.PlanDraft) || !allowedForPlan(domain.RoleReviewer, domain.PlanSubmitted) {
		t.Fatal("valid permission denied")
	}
	if allowedForPlan(domain.RoleReviewer, domain.PlanApproved) {
		t.Fatal("approved reviewer mutation allowed")
	}
}
