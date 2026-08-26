package db

import (
	"context"
	"database/sql"
	"path/filepath"
	"testing"
)

func TestFailedMigrationCanResumeAfterRestart(t *testing.T) {
	ctx := context.Background()
	conn, err := sql.Open("sqlite", filepath.Join(t.TempDir(), "legacy.db"))
	if err != nil {
		t.Fatal(err)
	}
	defer conn.Close()
	for _, statement := range []string{
		"CREATE TABLE schema_migrations(version INTEGER PRIMARY KEY, applied_at TEXT NOT NULL)",
		"INSERT INTO schema_migrations(version, applied_at) VALUES(1, datetime('now'))",
		"CREATE TABLE outbox_jobs(id TEXT PRIMARY KEY, kind TEXT NOT NULL, payload_json TEXT NOT NULL, status TEXT NOT NULL, attempts INTEGER NOT NULL, available_at TEXT NOT NULL, locked_until TEXT, last_error TEXT, created_at TEXT NOT NULL, updated_at TEXT NOT NULL)",
		"CREATE TABLE migration_conflict(value TEXT)",
		"CREATE INDEX idx_outbox_delivery_key ON migration_conflict(value)",
	} {
		if _, err := conn.ExecContext(ctx, statement); err != nil {
			t.Fatal(err)
		}
	}

	database := &Database{SQL: conn}
	if err := database.Migrate(ctx); err == nil {
		t.Fatal("migration unexpectedly succeeded with conflicting index")
	}
	var failedVersionCount int
	if err := conn.QueryRowContext(ctx,
		"SELECT COUNT(*) FROM schema_migrations WHERE version=2").Scan(&failedVersionCount); err != nil {
		t.Fatal(err)
	}
	if _, err := conn.ExecContext(ctx, "DROP INDEX idx_outbox_delivery_key"); err != nil {
		t.Fatal(err)
	}
	if err := database.Migrate(ctx); err != nil {
		t.Fatalf("retry migration: %v", err)
	}
	healthErr := Health(ctx, conn)
	if failedVersionCount != 0 || healthErr != nil {
		t.Fatalf("failed migration version count=%d health after retry=%v", failedVersionCount, healthErr)
	}
}
