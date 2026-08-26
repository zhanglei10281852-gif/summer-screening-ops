package service

import (
	"context"
	"github.com/zhanglei10281852-gif/summer-screening-ops/internal/db"
	"github.com/zhanglei10281852-gif/summer-screening-ops/internal/domain"
	"github.com/zhanglei10281852-gif/summer-screening-ops/internal/identity"
	"github.com/zhanglei10281852-gif/summer-screening-ops/internal/repository"
	"path/filepath"
	"testing"
	"time"
)

func TestReports(t *testing.T) {
	ctx := context.Background()
	database, err := db.Open(ctx, filepath.Join(t.TempDir(), "db"))
	if err != nil {
		t.Fatal(err)
	}
	defer database.Close()
	users := repository.UserRepo{DB: database.SQL}
	if err := users.EnsureDefaults(ctx, identity.HashPassword("p")); err != nil {
		t.Fatal(err)
	}
	films := repository.FilmRepo{DB: database.SQL}
	plans := repository.PlanRepo{DB: database.SQL}
	film := domainFilmForReport(t, ctx, films)
	now := time.Now().UTC()
	p := domainPlanForReport(film.ID, now)
	if err := plans.CreateWithRelations(ctx, p, "user-planner", "r"); err != nil {
		t.Fatal(err)
	}
	report := ReportService{database.SQL}
	counts, err := report.StatusCounts(ctx)
	if err != nil || counts["draft"] != 1 {
		t.Fatalf("counts=%v err=%v", counts, err)
	}
	capacity, err := report.CapacityByChannel(ctx)
	if err != nil || capacity["cinema"] != 100 {
		t.Fatalf("capacity=%v err=%v", capacity, err)
	}
}
func domainFilmForReport(t *testing.T, ctx context.Context, repo repository.FilmRepo) domain.Film {
	t.Helper()
	now := time.Now().UTC()
	f := domain.Film{ID: "report-film", Title: "Report Film", OriginalTitle: "Report", RuntimeMinutes: 100, Classification: "PG", Status: "draft", CreatedBy: "user-planner", CreatedAt: now, UpdatedAt: now}
	if err := repo.Create(ctx, f); err != nil {
		t.Fatal(err)
	}
	return f
}
func domainPlanForReport(filmID string, now time.Time) domain.ReleasePlan {
	return domain.ReleasePlan{ID: "report-plan", FilmID: filmID, TerritoryID: "territory-cn", PartnerID: "partner-global", Status: domain.PlanDraft, TargetDate: now, Version: 1, IdempotencyKey: "report-key", CreatedBy: "user-planner", CreatedAt: now, UpdatedAt: now, Windows: []domain.Window{{ID: "report-window", PlanID: "report-plan", Channel: domain.ChannelCinema, StartsAt: now.Add(time.Hour), EndsAt: now.Add(2 * time.Hour), Capacity: 100, State: "reserved", CreatedAt: now}}}
}
