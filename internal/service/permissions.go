package service

import (
	"fmt"
	"github.com/zhanglei10281852-gif/summer-screening-ops/internal/domain"
)

func requireRole(actual domain.Role, want domain.Role) error {
	if actual != want {
		return fmt.Errorf("%w: role %s required", domain.ErrForbidden, want)
	}
	return nil
}
func allowedForPlan(role domain.Role, status domain.PlanStatus) bool {
	if role == domain.RolePlanner {
		return status == domain.PlanDraft || status == domain.PlanSubmitted
	}
	if role == domain.RoleReviewer {
		return status == domain.PlanSubmitted
	}
	return false
}
