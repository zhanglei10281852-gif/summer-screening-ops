package idempotency

import (
	"context"
	"github.com/zhanglei10281852-gif/summer-screening-ops/internal/db"
	"path/filepath"
	"testing"
)

func TestHashAndStore(t *testing.T) {
	ctx := context.Background()
	database, err := db.Open(ctx, filepath.Join(t.TempDir(), "db"))
	if err != nil {
		t.Fatal(err)
	}
	defer database.Close()
	store := Store{database.SQL}
	hash := Hash([]byte(`{"film":"f"}`))
	if len(hash) != 64 {
		t.Fatal(hash)
	}
	if err := store.Put(ctx, "key", hash, 201, map[string]string{"id": "p"}); err != nil {
		t.Fatal(err)
	}
	record, ok, err := store.Get(ctx, "key", hash)
	if err != nil || !ok || record.StatusCode != 201 {
		t.Fatalf("record=%+v ok=%v err=%v", record, ok, err)
	}
	if _, ok, err := store.Get(ctx, "missing", hash); err != nil || ok {
		t.Fatalf("missing ok=%v err=%v", ok, err)
	}
}
func TestIdempotencyRejectsChangedRequest(t *testing.T) {
	ctx := context.Background()
	database, err := db.Open(ctx, filepath.Join(t.TempDir(), "db"))
	if err != nil {
		t.Fatal(err)
	}
	defer database.Close()
	store := Store{database.SQL}
	if err := store.Put(ctx, "key", "hash-a", 200, "ok"); err != nil {
		t.Fatal(err)
	}
	if _, _, err := store.Get(ctx, "key", "hash-b"); err == nil {
		t.Fatal("changed request accepted")
	}
}
