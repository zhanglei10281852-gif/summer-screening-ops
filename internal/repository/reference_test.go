package repository

import (
	"context"
	"github.com/zhanglei10281852-gif/summer-screening-ops/internal/db"
	"github.com/zhanglei10281852-gif/summer-screening-ops/internal/identity"
	"path/filepath"
	"testing"
)

func TestReferenceLists(t *testing.T) {
	ctx := context.Background()
	database, err := db.Open(ctx, filepath.Join(t.TempDir(), "db"))
	if err != nil {
		t.Fatal(err)
	}
	defer database.Close()
	users := UserRepo{database.SQL}
	if err := users.EnsureDefaults(ctx, identity.HashPassword("p")); err != nil {
		t.Fatal(err)
	}
	r := ReferenceRepo{database.SQL}
	territories, err := r.Territories(ctx)
	if err != nil || len(territories) < 2 {
		t.Fatalf("territories=%d err=%v", len(territories), err)
	}
	partners, err := r.Partners(ctx)
	if err != nil || len(partners) < 2 {
		t.Fatalf("partners=%d err=%v", len(partners), err)
	}
}
