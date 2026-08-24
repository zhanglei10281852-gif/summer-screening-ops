package worker

import (
	"context"
	"database/sql"
	"time"
)

type Recovery struct{ DB *sql.DB }

func (r Recovery) ResetExpiredLeases(ctx context.Context, now time.Time) (int64, error) {
	res, err := r.DB.ExecContext(ctx, "UPDATE outbox_jobs SET status='pending',locked_until=NULL,updated_at=? WHERE status='processing' AND locked_until<?", now.UTC().Format(time.RFC3339), now.UTC().Format(time.RFC3339))
	if err != nil {
		return 0, err
	}
	return res.RowsAffected()
}
