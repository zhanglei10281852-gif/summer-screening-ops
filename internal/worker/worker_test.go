package worker

import (
	"context"
	"github.com/zhanglei10281852-gif/summer-screening-ops/internal/db"
	"github.com/zhanglei10281852-gif/summer-screening-ops/internal/domain"
	"github.com/zhanglei10281852-gif/summer-screening-ops/internal/identity"
	"github.com/zhanglei10281852-gif/summer-screening-ops/internal/metrics"
	"github.com/zhanglei10281852-gif/summer-screening-ops/internal/repository"
	"log/slog"
	"os"
	"path/filepath"
	"testing"
	"time"
)

func workerFixture(t *testing.T) (*Worker, context.Context, *db.Database) {
	ctx := context.Background()
	database, err := db.Open(ctx, filepath.Join(t.TempDir(), "db"))
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { database.Close() })
	users := repository.UserRepo{DB: database.SQL}
	if err := users.EnsureDefaults(ctx, identity.HashPassword("pass")); err != nil {
		t.Fatal(err)
	}
	registry := metrics.New()
	w := &Worker{Jobs: repository.JobRepo{DB: database.SQL}, Sessions: repository.SessionRepo{DB: database.SQL}, Interval: time.Millisecond, Lease: time.Second, Logger: slog.New(slog.NewTextHandler(os.Stdout, nil)), Metrics: registry}
	return w, ctx, database
}
func TestProcessPlanCreated(t *testing.T) {
	w, ctx, _ := workerFixture(t)
	job := repositoryJob("plan.created", `{"plan_id":"p"}`)
	if err := w.process(ctx, job); err != nil {
		t.Fatal(err)
	}
}
func TestProcessMalformedPayload(t *testing.T) {
	w, ctx, _ := workerFixture(t)
	job := repositoryJob("plan.created", "bad")
	if err := w.process(ctx, job); err == nil {
		t.Fatal("malformed payload accepted")
	}
}
func TestRunStopsOnContext(t *testing.T) {
	w, ctx, _ := workerFixture(t)
	ctx, cancel := context.WithCancel(ctx)
	cancel()
	done := make(chan struct{})
	go func() { w.Run(ctx); close(done) }()
	select {
	case <-done:
	case <-time.After(time.Second):
		t.Fatal("worker did not stop")
	}
}
func repositoryJob(kind, payload string) domain.Job {
	return domain.Job{ID: "j", Kind: kind, PayloadJSON: payload}
}
