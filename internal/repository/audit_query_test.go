package repository

import (
	"github.com/zhanglei10281852-gif/summer-screening-ops/internal/audit"
	"testing"
)

func TestAuditQueryByEntity(t *testing.T) {
	f := newFixture(t)
	rec := audit.Recorder{DB: f.database.SQL}
	if err := rec.Record(f.ctx, audit.Event{ActorID: "user-planner", EntityType: "film", EntityID: "f", Action: "created", Before: nil, After: map[string]string{"status": "draft"}, RequestID: "r"}); err != nil {
		t.Fatal(err)
	}
	repo := AuditQueryRepo{f.database.SQL}
	events, err := repo.ByEntity(f.ctx, "film", "f", 5)
	if err != nil || len(events) != 1 {
		t.Fatalf("events=%d err=%v", len(events), err)
	}
}
