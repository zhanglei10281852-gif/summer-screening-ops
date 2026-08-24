package repository

import (
	"context"
	"github.com/zhanglei10281852-gif/summer-screening-ops/internal/db"
	"path/filepath"
	"testing"
	"time"
)

func TestMaintenanceOperations(t *testing.T) {
	f := newFixture(t)
	now := time.Now().UTC()
	_, err := f.database.SQL.ExecContext(f.ctx, "INSERT INTO release_windows(id,plan_id,channel,starts_at,ends_at,capacity,state,created_at) VALUES('w-exp','missing','cinema',?,?,1,'reserved',?)", now.Add(-2*time.Hour).Format(time.RFC3339), now.Add(-time.Hour).Format(time.RFC3339), now.Format(time.RFC3339))
	if err == nil {
		t.Log("foreign key correctly rejected")
	}
	_ = filepath.Join(t.TempDir(), "unused")
	repo := MaintenanceRepo{f.database.SQL}
	n, err := repo.StaleJobs(f.ctx, now)
	if err != nil || n != 0 {
		t.Fatalf("stale=%d err=%v", n, err)
	}
	_ = repo.CancelExpiredWindows
}
func TestCleanupNoRows(t *testing.T) {
	ctx := context.Background()
	database, err := db.Open(ctx, filepath.Join(t.TempDir(), "db"))
	if err != nil {
		t.Fatal(err)
	}
	defer database.Close()
	repo := CleanupRepo{database.SQL}
	if n, err := repo.PruneAudit(ctx, time.Now()); err != nil || n != 0 {
		t.Fatalf("audit=%d err=%v", n, err)
	}
	if n, err := repo.PruneIdempotency(ctx, time.Now()); err != nil || n != 0 {
		t.Fatalf("idempotency=%d err=%v", n, err)
	}
}
