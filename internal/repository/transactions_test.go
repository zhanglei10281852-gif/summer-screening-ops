package repository

import (
	"context"
	"github.com/zhanglei10281852-gif/summer-screening-ops/internal/db"
	"path/filepath"
	"testing"
)

func TestTransactionHelpers(t *testing.T) {
	ctx := context.Background()
	database, err := db.Open(ctx, filepath.Join(t.TempDir(), "db"))
	if err != nil {
		t.Fatal(err)
	}
	defer database.Close()
	if err := execTransaction(ctx, database.SQL, "INSERT INTO territories(id,code,name,timezone) VALUES('t1','T1','T1','UTC')"); err != nil {
		t.Fatal(err)
	}
	if err := execTransaction(ctx, database.SQL, "INSERT INTO territories(id,code,name,timezone) VALUES('t2','T2','T2','UTC')", "INSERT INTO territories(id,code,name,timezone) VALUES('t2','T2','dup','UTC')"); err == nil {
		t.Fatal("failed transaction committed")
	}
	var count int
	if err := database.SQL.QueryRowContext(ctx, "SELECT COUNT(*) FROM territories WHERE id IN ('t2')").Scan(&count); err != nil {
		t.Fatal(err)
	}
	if count != 0 {
		t.Fatal("rollback failed")
	}
}
