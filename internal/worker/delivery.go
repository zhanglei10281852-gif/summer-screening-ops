package worker

import (
	"context"
	"log/slog"
)

type PlanDelivery interface {
	DeliverPlan(context.Context, string) error
}

type LogPlanDelivery struct {
	Logger *slog.Logger
}

func (d LogPlanDelivery) DeliverPlan(_ context.Context, planID string) error {
	d.Logger.Info("dispatch release plan", "plan_id", planID)
	return nil
}
