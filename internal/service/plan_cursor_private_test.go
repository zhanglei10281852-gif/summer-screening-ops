package service

import (
	"context"
	"testing"
	"time"

	"github.com/zhanglei10281852-gif/summer-screening-ops/internal/domain"
)

func TestPlanListReleasesCursorBeforeNextQuery(t *testing.T) {
	s := setup(t)
	firstFilm := createFilm(t, s)
	_ = createPlan(t, s, firstFilm)
	secondFilm := createFilm(t, s)
	start := time.Now().UTC().Add(48 * time.Hour).Truncate(time.Second)
	_, err := s.plans.Create(s.ctx, "user-planner", "request-second", domain.CreatePlanInput{
		FilmID:         secondFilm.ID,
		TerritoryID:    "territory-cn",
		PartnerID:      "partner-global",
		TargetDate:     start.Format("2006-01-02"),
		IdempotencyKey: "idem-second-plan",
		Windows: []domain.WindowInput{{
			Channel:  domain.ChannelCinema,
			StartsAt: start.Format(time.RFC3339),
			EndsAt:   start.Add(7 * 24 * time.Hour).Format(time.RFC3339),
			Capacity: 180,
		}},
	})
	if err != nil {
		t.Fatal(err)
	}

	s.plans.Plans.DB.SetMaxOpenConns(1)
	items, err := s.plans.List(s.ctx, "draft", 1, 0)
	if err != nil || len(items) != 1 {
		t.Fatalf("first page items=%d error=%v", len(items), err)
	}
	queryCtx, cancel := context.WithTimeout(s.ctx, 150*time.Millisecond)
	defer cancel()
	var value int
	queryErr := s.plans.Plans.DB.QueryRowContext(queryCtx, "SELECT 1").Scan(&value)
	if queryErr != nil || value != 1 {
		t.Fatalf("database unavailable after paged list: value=%d error=%v", value, queryErr)
	}
}
