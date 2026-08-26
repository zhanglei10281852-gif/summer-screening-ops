package service

import (
	"context"
	"testing"
	"time"

	"github.com/zhanglei10281852-gif/summer-screening-ops/internal/domain"
)

func TestCancelledPlanCreationDoesNotPersist(t *testing.T) {
	s := setup(t)
	film, err := s.films.Create(s.ctx, "user-planner", domain.CreateFilmInput{
		Title:          "取消发行测试片",
		OriginalTitle:  "Cancelled Release",
		RuntimeMinutes: 118,
	})
	if err != nil {
		t.Fatal(err)
	}

	ctx, cancel := context.WithCancel(s.ctx)
	cancel()
	start := time.Now().UTC().Add(24 * time.Hour).Truncate(time.Second)
	_, createErr := s.plans.Create(ctx, "user-planner", "request-cancelled", domain.CreatePlanInput{
		FilmID:         film.ID,
		TerritoryID:    "territory-cn",
		PartnerID:      "partner-global",
		TargetDate:     start.Format("2006-01-02"),
		IdempotencyKey: "cancelled-plan-create",
		Windows: []domain.WindowInput{{
			Channel:  domain.ChannelCinema,
			StartsAt: start.Format(time.RFC3339),
			EndsAt:   start.Add(48 * time.Hour).Format(time.RFC3339),
			Capacity: 80,
		}},
	})

	counts := map[string]int{}
	for _, table := range []string{"release_plans", "release_windows", "audit_events", "outbox_jobs"} {
		var count int
		if err := s.plans.Plans.DB.QueryRowContext(s.ctx, "SELECT COUNT(*) FROM "+table).Scan(&count); err != nil {
			t.Fatal(err)
		}
		counts[table] = count
	}
	if createErr == nil || counts["release_plans"] != 0 || counts["release_windows"] != 0 || counts["audit_events"] != 0 || counts["outbox_jobs"] != 0 {
		t.Fatalf("cancelled create error=%v persisted=%v", createErr, counts)
	}
}
