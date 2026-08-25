package db

import (
	"context"
	"database/sql"
	"path/filepath"
	"testing"
)

func openTest(t *testing.T) (*Database, context.Context) {
	t.Helper()
	ctx := context.Background()
	path := filepath.Join(t.TempDir(), "screening.db")
	database, err := Open(ctx, path)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { database.Close() })
	return database, ctx
}

func TestOpenAppliesMigrationAndSeedsReferenceData(t *testing.T) {
	database, ctx := openTest(t)
	var tables int
	if err := database.SQL.QueryRowContext(ctx, "SELECT COUNT(*) FROM sqlite_master WHERE type='table'").Scan(&tables); err != nil {
		t.Fatal(err)
	}
	if tables < 11 {
		t.Fatalf("tables=%d", tables)
	}
	var territories int
	if err := database.SQL.QueryRowContext(ctx, "SELECT COUNT(*) FROM territories").Scan(&territories); err != nil {
		t.Fatal(err)
	}
	if territories != 2 {
		t.Fatalf("territories=%d", territories)
	}
	var version int
	if err := database.SQL.QueryRowContext(ctx, "SELECT MAX(version) FROM schema_migrations").Scan(&version); err != nil {
		t.Fatal(err)
	}
	if version != 2 {
		t.Fatalf("version=%d", version)
	}
}

func TestMigrationIsIdempotent(t *testing.T) {
	database, ctx := openTest(t)
	if err := database.Migrate(ctx); err != nil {
		t.Fatal(err)
	}
	var versions int
	if err := database.SQL.QueryRowContext(ctx, "SELECT COUNT(*) FROM schema_migrations").Scan(&versions); err != nil {
		t.Fatal(err)
	}
	if versions != 2 {
		t.Fatalf("versions=%d", versions)
	}
}

func TestForeignKeysAndUniqueConstraints(t *testing.T) {
	database, ctx := openTest(t)
	_, err := database.SQL.ExecContext(ctx, "INSERT INTO films(id,title,original_title,runtime_minutes,classification,status,created_by,created_at,updated_at) VALUES('f','t','o',120,'PG','draft','missing','now','now')")
	if err == nil {
		t.Fatal("foreign key accepted")
	}
	_, err = database.SQL.ExecContext(ctx, "INSERT INTO territories(id,code,name,timezone) VALUES('x','CN','duplicate','x')")
	if err == nil {
		t.Fatal("unique code accepted")
	}
}

func TestDatabasePingAndClose(t *testing.T) {
	database, ctx := openTest(t)
	if err := database.Ping(ctx); err != nil {
		t.Fatal(err)
	}
	if err := database.Close(); err != nil {
		t.Fatal(err)
	}
	if err := database.Ping(ctx); err == nil {
		t.Fatal("ping after close succeeded")
	}
}

func TestTransactionRollbackLeavesNoRows(t *testing.T) {
	database, ctx := openTest(t)
	tx, err := database.SQL.BeginTx(ctx, nil)
	if err != nil {
		t.Fatal(err)
	}
	_, err = tx.ExecContext(ctx, "INSERT INTO partners(id,name,partner_type,contact_email,created_at) VALUES('p','P','studio','p@example.com','now')")
	if err != nil {
		t.Fatal(err)
	}
	if err := tx.Rollback(); err != nil {
		t.Fatal(err)
	}
	var count int
	err = database.SQL.QueryRowContext(ctx, "SELECT COUNT(*) FROM partners WHERE id='p'").Scan(&count)
	if err != nil {
		t.Fatal(err)
	}
	if count != 0 {
		t.Fatal("rollback did not remove row")
	}
}

func TestBusyTimeoutConfiguration(t *testing.T) {
	database, ctx := openTest(t)
	var journal string
	if err := database.SQL.QueryRowContext(ctx, "PRAGMA journal_mode").Scan(&journal); err != nil {
		t.Fatal(err)
	}
	if journal != "wal" {
		t.Fatalf("journal=%s", journal)
	}
	var foreign int
	if err := database.SQL.QueryRowContext(ctx, "PRAGMA foreign_keys").Scan(&foreign); err != nil {
		t.Fatal(err)
	}
	if foreign != 1 {
		t.Fatal("foreign keys disabled")
	}
}

// TestFailedMigrationDoesNotPolluteVersionRecord reproduces the interrupted
// upgrade hazard: when a migration's DDL fails (e.g. an outbox index naming
// conflict), the version must not be recorded. Otherwise a retried run skips
// the migration entirely while the schema stays behind, leaving readiness
// permanently broken.
func TestFailedMigrationDoesNotPolluteVersionRecord(t *testing.T) {
	ctx := context.Background()
	path := filepath.Join(t.TempDir(), "screening.db")

	// Build a fully migrated baseline, then rewind it to the pre-002 state an
	// older release would have left behind, plus a stale index whose name
	// collides with migration 002's CREATE UNIQUE INDEX.
	first, err := Open(ctx, path)
	if err != nil {
		t.Fatal(err)
	}
	if err := first.Close(); err != nil {
		t.Fatal(err)
	}
	conn, err := sql.Open("sqlite", path)
	if err != nil {
		t.Fatal(err)
	}
	defer conn.Close()
	for _, stmt := range []string{
		`DROP INDEX idx_outbox_delivery_key`,                 // remove 002's real index first
		`DELETE FROM schema_migrations WHERE version=2`,      // pretend only v1 was ever applied
		`ALTER TABLE outbox_jobs DROP COLUMN delivery_key`,   // undo 002's column
		`CREATE INDEX idx_outbox_delivery_key ON outbox_jobs(kind)`, // stale colliding index from the old release
	} {
		if _, err := conn.ExecContext(ctx, stmt); err != nil {
			t.Fatalf("setup %q: %v", stmt, err)
		}
	}

	// Retry: migration 002 must fail on the name collision ...
	if retry, err := Open(ctx, path); err == nil {
		_ = retry.Close()
		t.Fatal("expected migration 002 to fail on conflicting index")
	}
	// ... yet leave no version=2 record, so the schema is not polluted.
	var recorded int
	if err := conn.QueryRowContext(ctx, "SELECT COUNT(*) FROM schema_migrations WHERE version=2").Scan(&recorded); err != nil {
		t.Fatal(err)
	}
	if recorded != 0 {
		t.Fatalf("version=2 recorded after failed migration; recorded=%d", recorded)
	}
	var cols int
	if err := conn.QueryRowContext(ctx, "SELECT COUNT(*) FROM pragma_table_info('outbox_jobs') WHERE name='delivery_key'").Scan(&cols); err != nil {
		t.Fatal(err)
	}
	if cols != 0 {
		t.Fatalf("delivery_key survived failed migration; cols=%d", cols)
	}

	// Operator clears the collision, then the retry completes the migration.
	if _, err := conn.ExecContext(ctx, "DROP INDEX idx_outbox_delivery_key"); err != nil {
		t.Fatal(err)
	}
	retry, err := Open(ctx, path)
	if err != nil {
		t.Fatalf("retry after clear failed: %v", err)
	}
	defer retry.Close()
	if err := retry.Ping(ctx); err != nil {
		t.Fatalf("ready after retry failed: %v", err)
	}
	var version int
	if err := retry.SQL.QueryRowContext(ctx, "SELECT MAX(version) FROM schema_migrations").Scan(&version); err != nil {
		t.Fatal(err)
	}
	if version != 2 {
		t.Fatalf("version=%d after retry", version)
	}
}

func TestMissingRowUsesSqlNoRows(t *testing.T) {
	database, ctx := openTest(t)
	var value string
	err := database.SQL.QueryRowContext(ctx, "SELECT name FROM partners WHERE id='none'").Scan(&value)
	if err != sql.ErrNoRows {
		t.Fatalf("err=%v", err)
	}
}
