package service

import (
	"errors"
	"testing"
	"time"

	"github.com/zhanglei10281852-gif/summer-screening-ops/internal/domain"
)

func TestCreateBatchRollsBackEarlierPlansOnValidationFailure(t *testing.T) {
	s := setup(t)
	film := createFilm(t, s)
	start := time.Now().UTC().Add(24 * time.Hour).Truncate(time.Second)
	valid := domain.CreatePlanInput{
		FilmID:         film.ID,
		TerritoryID:    "territory-cn",
		PartnerID:      "partner-global",
		TargetDate:     start.Format("2006-01-02"),
		IdempotencyKey: "batch-valid-first",
		Windows: []domain.WindowInput{{
			Channel: domain.ChannelCinema, StartsAt: start.Format(time.RFC3339),
			EndsAt: start.Add(48 * time.Hour).Format(time.RFC3339), Capacity: 120,
		}},
	}
	invalid := valid
	invalid.IdempotencyKey = "batch-invalid-second"
	invalid.TargetDate = "not-a-date"

	_, batchErr := s.plans.CreateBatch(s.ctx, "user-planner", "batch-import", []domain.CreatePlanInput{valid, invalid})
	counts := map[string]int{}
	for _, table := range []string{"release_plans", "release_windows", "audit_events", "outbox_jobs"} {
		var count int
		if err := s.plans.Plans.DB.QueryRowContext(s.ctx, "SELECT COUNT(*) FROM "+table).Scan(&count); err != nil {
			t.Fatal(err)
		}
		counts[table] = count
	}
	if !errors.Is(batchErr, domain.ErrValidation) || counts["release_plans"] != 0 ||
		counts["release_windows"] != 0 || counts["audit_events"] != 0 || counts["outbox_jobs"] != 0 {
		t.Fatalf("batch error=%v persisted rows=%v", batchErr, counts)
	}
}
