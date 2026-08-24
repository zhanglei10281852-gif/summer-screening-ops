package service

import (
	"errors"
	"testing"
	"time"

	"github.com/zhanglei10281852-gif/summer-screening-ops/internal/domain"
)

func TestFailedPlanValidationReleasesIdempotencyReservation(t *testing.T) {
	s := setup(t)
	start := time.Now().UTC().Add(24 * time.Hour).Truncate(time.Second)
	input := domain.CreatePlanInput{
		FilmID: "missing-film", TerritoryID: "territory-cn", PartnerID: "partner-global",
		TargetDate: start.Format("2006-01-02"), IdempotencyKey: "retry-after-validation",
		Windows: []domain.WindowInput{{Channel: domain.ChannelCinema, StartsAt: start.Format(time.RFC3339), EndsAt: start.Add(24 * time.Hour).Format(time.RFC3339), Capacity: 90}},
	}
	_, firstErr := s.plans.Create(s.ctx, "user-planner", "request-invalid", input)
	film := createFilm(t, s)
	input.FilmID = film.ID
	retried, retryErr := s.plans.Create(s.ctx, "user-planner", "request-corrected", input)
	var reservations int
	if err := s.plans.Idempotency.DB.QueryRowContext(s.ctx,
		"SELECT COUNT(*) FROM idempotency_keys WHERE key=?", input.IdempotencyKey).Scan(&reservations); err != nil {
		t.Fatal(err)
	}
	if !errors.Is(firstErr, domain.ErrNotFound) || retryErr != nil || retried.ID == "" || reservations != 0 {
		t.Fatalf("first error=%v retry=%v plan=%s reservations=%d", firstErr, retryErr, retried.ID, reservations)
	}
}
