package worker

import (
	"context"
	"testing"
	"time"
)

type recordingPlanDelivery struct {
	planIDs []string
}

func (d *recordingPlanDelivery) DeliverPlan(_ context.Context, planID string) error {
	d.planIDs = append(d.planIDs, planID)
	return nil
}

func TestCompletionFailureDoesNotRedeliverAfterLeaseRecovery(t *testing.T) {
	w, ctx, database := workerFixture(t)
	delivery := &recordingPlanDelivery{}
	w.Delivery = delivery
	now := time.Now().UTC().Truncate(time.Second)
	_, err := database.SQL.ExecContext(ctx, `INSERT INTO outbox_jobs(
		id,kind,payload_json,status,attempts,available_at,created_at,updated_at
	) VALUES(?,?,?,?,?,?,?,?)`, "job-partner-delivery", "plan.created", `{"plan_id":"plan-odyssey"}`,
		"pending", 0, now.Add(-time.Second).Format(time.RFC3339), now.Format(time.RFC3339), now.Format(time.RFC3339))
	if err != nil {
		t.Fatal(err)
	}
	_, err = database.SQL.ExecContext(ctx, `CREATE TRIGGER fail_job_complete
		BEFORE UPDATE OF status ON outbox_jobs
		WHEN NEW.id='job-partner-delivery' AND NEW.status='done'
		BEGIN SELECT RAISE(ABORT, 'completion unavailable'); END`)
	if err != nil {
		t.Fatal(err)
	}
	w.tick(ctx, now)
	if _, err := database.SQL.ExecContext(ctx, "DROP TRIGGER fail_job_complete"); err != nil {
		t.Fatal(err)
	}
	restarted := &Worker{
		Jobs: w.Jobs, Sessions: w.Sessions, Interval: w.Interval, Lease: w.Lease,
		Logger: w.Logger, Metrics: w.Metrics, Delivery: delivery,
	}
	restarted.tick(ctx, now.Add(w.Lease+time.Second))
	var status string
	if err := database.SQL.QueryRowContext(ctx,
		"SELECT status FROM outbox_jobs WHERE id=?", "job-partner-delivery").Scan(&status); err != nil {
		t.Fatal(err)
	}
	if len(delivery.planIDs) != 1 || delivery.planIDs[0] != "plan-odyssey" || status != "done" {
		t.Fatalf("deliveries=%v status=%s", delivery.planIDs, status)
	}
}
