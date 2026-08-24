package repository

import (
	"context"
	"database/sql"
	"time"
)

type MaintenanceRepo struct{ DB *sql.DB }

func (r MaintenanceRepo) CancelExpiredWindows(ctx context.Context, now time.Time) (int64, error) {
	res, err := r.DB.ExecContext(ctx, "UPDATE release_windows SET state='cancelled' WHERE state='reserved' AND ends_at<?", now.UTC().Format(time.RFC3339))
	if err != nil {
		return 0, err
	}
	return res.RowsAffected()
}
func (r MaintenanceRepo) StaleJobs(ctx context.Context, now time.Time) (int, error) {
	var n int
	err := r.DB.QueryRowContext(ctx, "SELECT COUNT(*) FROM outbox_jobs WHERE status='processing' AND locked_until<?", now.UTC().Format(time.RFC3339)).Scan(&n)
	return n, err
}
