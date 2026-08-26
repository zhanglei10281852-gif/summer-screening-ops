package repository

import (
	"context"
	"database/sql"
	"time"
)

type CleanupRepo struct{ DB *sql.DB }

func (r CleanupRepo) PruneAudit(ctx context.Context, before time.Time) (int64, error) {
	res, err := r.DB.ExecContext(ctx, "DELETE FROM audit_events WHERE created_at<?", before.UTC().Format(time.RFC3339))
	if err != nil {
		return 0, err
	}
	return res.RowsAffected()
}
func (r CleanupRepo) PruneIdempotency(ctx context.Context, before time.Time) (int64, error) {
	res, err := r.DB.ExecContext(ctx, "DELETE FROM idempotency_keys WHERE created_at<?", before.UTC().Format(time.RFC3339))
	if err != nil {
		return 0, err
	}
	return res.RowsAffected()
}
