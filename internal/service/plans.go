package service

import (
	"context"
	"fmt"
	"github.com/zhanglei10281852-gif/summer-screening-ops/internal/audit"
	"github.com/zhanglei10281852-gif/summer-screening-ops/internal/domain"
	"github.com/zhanglei10281852-gif/summer-screening-ops/internal/idempotency"
	"github.com/zhanglei10281852-gif/summer-screening-ops/internal/repository"
	"time"
)

type PlanService struct {
	Plans       repository.PlanRepo
	Films       repository.FilmRepo
	Idempotency idempotency.Store
	Audit       audit.Recorder
}

func (s PlanService) Create(ctx context.Context, actorID, requestID string, in domain.CreatePlanInput) (domain.ReleasePlan, error) {
	p, err := s.buildPlan(ctx, actorID, in)
	if err != nil {
		return domain.ReleasePlan{}, err
	}
	if err := s.Plans.CreateWithRelations(ctx, p, actorID, requestID); err != nil {
		return domain.ReleasePlan{}, fmt.Errorf("create plan: %w", err)
	}
	return p, nil
}
// buildPlan validates a single input and assembles the corresponding release
// plan (with windows) without persisting anything. It is reused by the batch
// path so that every item can be validated before the batch transaction opens.
func (s PlanService) buildPlan(ctx context.Context, actorID string, in domain.CreatePlanInput) (domain.ReleasePlan, error) {
	if in.FilmID == "" || in.TerritoryID == "" || in.PartnerID == "" || in.IdempotencyKey == "" {
		return domain.ReleasePlan{}, domain.ErrValidation
	}
	if _, err := s.Films.Get(ctx, in.FilmID); err != nil {
		return domain.ReleasePlan{}, err
	}
	target, err := time.Parse("2006-01-02", in.TargetDate)
	if err != nil {
		return domain.ReleasePlan{}, domain.ErrValidation
	}
	now := time.Now().UTC()
	p := domain.ReleasePlan{ID: fmt.Sprintf("plan-%d", now.UnixNano()), FilmID: in.FilmID, TerritoryID: in.TerritoryID, PartnerID: in.PartnerID, Status: domain.PlanDraft, TargetDate: target, Notes: in.Notes, Version: 1, IdempotencyKey: in.IdempotencyKey, CreatedBy: actorID, CreatedAt: now, UpdatedAt: now}
	for i, w := range in.Windows {
		start, e := time.Parse(time.RFC3339, w.StartsAt)
		if e != nil {
			return domain.ReleasePlan{}, domain.ErrValidation
		}
		end, e := time.Parse(time.RFC3339, w.EndsAt)
		if e != nil || !end.After(start) || w.Capacity <= 0 {
			return domain.ReleasePlan{}, domain.ErrValidation
		}
		p.Windows = append(p.Windows, domain.Window{ID: fmt.Sprintf("window-%d-%d", now.UnixNano(), i), PlanID: p.ID, Channel: w.Channel, StartsAt: start, EndsAt: end, Capacity: w.Capacity, State: "reserved", CreatedAt: now})
	}
	return p, nil
}
func (s PlanService) CreateBatch(ctx context.Context, actorID, requestID string, inputs []domain.CreatePlanInput) ([]domain.ReleasePlan, error) {
	if len(inputs) == 0 {
		return nil, domain.ErrValidation
	}
	// Build and validate every plan before opening the transaction, so a later
	// invalid item cannot leave earlier committed plans behind. The whole batch
	// is then persisted in a single all-or-nothing transaction.
	plans := make([]domain.ReleasePlan, 0, len(inputs))
	for index, input := range inputs {
		p, err := s.buildPlan(ctx, actorID, input)
		if err != nil {
			return nil, fmt.Errorf("create batch item %d: %w", index, err)
		}
		plans = append(plans, p)
	}
	if err := s.Plans.CreateBatchWithRelations(ctx, plans, actorID, requestID); err != nil {
		return nil, fmt.Errorf("create batch: %w", err)
	}
	return plans, nil
}
func (s PlanService) Get(ctx context.Context, id string) (domain.ReleasePlan, error) {
	p, err := s.Plans.Get(ctx, id)
	if err != nil {
		return p, err
	}
	p.Windows, err = s.Plans.Windows(ctx, id)
	return p, err
}
func (s PlanService) List(ctx context.Context, status string, limit, offset int) ([]domain.ReleasePlan, error) {
	if limit <= 0 || limit > 100 {
		limit = 20
	}
	if offset < 0 {
		offset = 0
	}
	return s.Plans.List(ctx, status, limit, offset)
}
func (s PlanService) Submit(ctx context.Context, actorID, requestID, id string, version int) (domain.ReleasePlan, error) {
	p, err := s.Plans.Get(ctx, id)
	if err != nil {
		return p, err
	}
	if p.CreatedBy != actorID {
		return p, domain.ErrForbidden
	}
	if p.Status != domain.PlanDraft {
		return p, domain.ErrInvalidState
	}
	return s.Plans.Transition(ctx, id, domain.PlanDraft, domain.PlanSubmitted, actorID, version, requestID)
}
func (s PlanService) Approve(ctx context.Context, reviewerID, requestID, id string, version int, approve bool) (domain.ReleasePlan, error) {
	p, err := s.Plans.Get(ctx, id)
	if err != nil {
		return p, err
	}
	if p.Status != domain.PlanSubmitted {
		return p, domain.ErrInvalidState
	}
	next := domain.PlanRejected
	if approve {
		next = domain.PlanApproved
	}
	return s.Plans.Transition(ctx, id, domain.PlanSubmitted, next, reviewerID, version, requestID)
}
