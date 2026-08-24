package repository

import (
	"github.com/zhanglei10281852-gif/summer-screening-ops/internal/identity"
	"testing"
	"time"
)

func TestPlanQueries(t *testing.T) {
	f := newFixture(t)
	p := samplePlan(t, f)
	q := QueryRepo{f.database.SQL}
	summary, err := q.PlanSummary(f.ctx, p.ID)
	if err != nil {
		t.Fatal(err)
	}
	if summary["film_title"] != "奥德赛" || summary["windows"] != 1 {
		t.Fatal(summary)
	}
	count, err := q.RecentPlans(f.ctx, time.Now().Add(-time.Hour))
	if err != nil || count != 1 {
		t.Fatalf("count=%d err=%v", count, err)
	}
	_ = identity.TokenHash("unused")
}
