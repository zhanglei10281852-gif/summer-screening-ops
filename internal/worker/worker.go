package worker

import (
	"context"
	"encoding/json"
	"github.com/zhanglei10281852-gif/summer-screening-ops/internal/domain"
	"github.com/zhanglei10281852-gif/summer-screening-ops/internal/metrics"
	"github.com/zhanglei10281852-gif/summer-screening-ops/internal/repository"
	"log/slog"
	"time"
)

type Worker struct {
	Jobs            repository.JobRepo
	Sessions        repository.SessionRepo
	Interval, Lease time.Duration
	Logger          *slog.Logger
	Metrics         *metrics.Registry
	Handlers        HandlerRegistry
}

func (w *Worker) Run(ctx context.Context) {
	ticker := time.NewTicker(w.Interval)
	defer ticker.Stop()
	for {
		select {
		case <-ctx.Done():
			return
		case now := <-ticker.C:
			w.tick(ctx, now)
		}
	}
}
func (w *Worker) tick(ctx context.Context, now time.Time) {
	job, err := w.Jobs.Claim(ctx, now, w.Lease)
	if err == domain.ErrNotFound {
		_, _ = w.Sessions.PurgeExpired(ctx, now)
		return
	}
	if err != nil {
		w.Logger.Error("claim job", "error", err)
		return
	}
	w.Metrics.Jobs.Add(1)
	if err := w.process(ctx, job); err != nil {
		permanent := job.Attempts >= 3
		next := now.Add(w.Interval * time.Duration(job.Attempts+1))
		_ = w.Jobs.Fail(ctx, job.ID, err.Error(), next, permanent)
		w.Logger.Error("job failed", "id", job.ID, "attempts", job.Attempts, "error", err)
		return
	}
	_ = w.Jobs.Complete(ctx, job.ID)
}
func (w *Worker) process(ctx context.Context, j domain.Job) error {
	if handled, err := w.Handlers.Dispatch(ctx, j); handled {
		return err
	}
	switch j.Kind {
	case "plan.created":
		var payload map[string]any
		if err := json.Unmarshal([]byte(j.PayloadJSON), &payload); err != nil {
			return err
		}
		w.Logger.Info("dispatch release plan", "plan_id", payload["plan_id"])
	case "session.cleanup":
		_, err := w.Sessions.PurgeExpired(ctx, time.Now().UTC())
		return err
	}
	return nil
}
