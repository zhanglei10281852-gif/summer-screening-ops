package audit

import (
	"context"
	"github.com/zhanglei10281852-gif/summer-screening-ops/internal/db"
	"github.com/zhanglei10281852-gif/summer-screening-ops/internal/identity"
	"github.com/zhanglei10281852-gif/summer-screening-ops/internal/repository"
	"path/filepath"
	"testing"
)

func TestRecorderAndRecent(t *testing.T) {
	ctx := context.Background()
	database, err := db.Open(ctx, filepath.Join(t.TempDir(), "db"))
	if err != nil {
		t.Fatal(err)
	}
	defer database.Close()
	users := repository.UserRepo{DB: database.SQL}
	if err := users.EnsureDefaults(ctx, identity.HashPassword("pass")); err != nil {
		t.Fatal(err)
	}
	r := Recorder{database.SQL}
	if err := r.Record(ctx, Event{ActorID: "user-planner", EntityType: "release_plan", EntityID: "p", Action: "submitted", Before: map[string]string{"status": "draft"}, After: map[string]string{"status": "submitted"}, RequestID: "req"}); err != nil {
		t.Fatal(err)
	}
	events, err := r.Recent(ctx, 5)
	if err != nil || len(events) != 1 {
		t.Fatalf("events=%v err=%v", events, err)
	}
	if events[0]["action"] != "submitted" {
		t.Fatal(events[0])
	}
}
