package db

import (
	"context"
	"path/filepath"
	"testing"
)

func TestHealthAndTableCounts(t *testing.T) {
	ctx := context.Background()
	database, err := Open(ctx, filepath.Join(t.TempDir(), "db"))
	if err != nil {
		t.Fatal(err)
	}
	defer database.Close()
	if err := Health(ctx, database.SQL); err != nil {
		t.Fatal(err)
	}
	counts, err := TableCounts(ctx, database.SQL)
	if err != nil {
		t.Fatal(err)
	}
	for _, name := range []string{"users", "territories", "partners"} {
		if _, ok := counts[name]; !ok {
			t.Fatalf("missing %s", name)
		}
	}
}
