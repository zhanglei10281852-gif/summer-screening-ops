package repository

import (
	"context"
	"database/sql"
	"github.com/zhanglei10281852-gif/summer-screening-ops/internal/domain"
	"time"
)

type JobRepo struct{ DB *sql.DB }

func (r JobRepo) Claim(ctx context.Context, now time.Time, lease time.Duration) (domain.Job, error) {
	tx, err := r.DB.BeginTx(ctx, nil)
	if err != nil {
		return domain.Job{}, err
	}
	defer tx.Rollback()
	var j domain.Job
	var available, lockedUntil, created, updated string
	err = tx.QueryRowContext(ctx, "SELECT id,kind,payload_json,status,attempts,available_at,COALESCE(locked_until,''),COALESCE(last_error,''),created_at,updated_at FROM outbox_jobs WHERE (status='pending' AND available_at<=?) OR (status='processing' AND locked_until<?) ORDER BY available_at LIMIT 1", now.UTC().Format(time.RFC3339), now.UTC().Format(time.RFC3339)).Scan(&j.ID, &j.Kind, &j.PayloadJSON, &j.Status, &j.Attempts, &available, &lockedUntil, &j.LastError, &created, &updated)
	if err == sql.ErrNoRows {
		return j, domain.ErrNotFound
	}
	if err != nil {
		return j, err
	}
	locked := now.Add(lease).UTC().Format(time.RFC3339)
	if _, err = tx.ExecContext(ctx, "UPDATE outbox_jobs SET status='processing',attempts=attempts+1,locked_until=?,updated_at=? WHERE id=?", locked, now.UTC().Format(time.RFC3339), j.ID); err != nil {
		return j, err
	}
	if err = tx.Commit(); err != nil {
		return j, err
	}
	j.Attempts++
	j.Status = "processing"
	j.AvailableAt, _ = time.Parse(time.RFC3339, available)
	if lockedUntil != "" {
		t, _ := time.Parse(time.RFC3339, lockedUntil)
		j.LockedUntil = &t
	}
	j.CreatedAt, _ = time.Parse(time.RFC3339, created)
	j.UpdatedAt, _ = time.Parse(time.RFC3339, updated)
	return j, nil
}
func (r JobRepo) Complete(ctx context.Context, id string) error {
	_, err := r.DB.ExecContext(ctx, "UPDATE outbox_jobs SET status='done',locked_until=NULL,updated_at=? WHERE id=?", time.Now().UTC().Format(time.RFC3339), id)
	return err
}
func (r JobRepo) Fail(ctx context.Context, id, msg string, retryAt time.Time, permanent bool) error {
	status := "pending"
	if permanent {
		status = "failed"
	}
	_, err := r.DB.ExecContext(ctx, "UPDATE outbox_jobs SET status=?,last_error=?,locked_until=NULL,available_at=?,updated_at=? WHERE id=?", status, msg, retryAt.UTC().Format(time.RFC3339), time.Now().UTC().Format(time.RFC3339), id)
	return err
}
func (r JobRepo) List(ctx context.Context, limit int) ([]domain.Job, error) {
	rows, err := r.DB.QueryContext(ctx, "SELECT id,kind,payload_json,status,attempts,available_at,COALESCE(last_error,''),created_at,updated_at FROM outbox_jobs ORDER BY created_at DESC LIMIT ?", limit)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := []domain.Job{}
	for rows.Next() {
		var j domain.Job
		var a, c, u string
		if err := rows.Scan(&j.ID, &j.Kind, &j.PayloadJSON, &j.Status, &j.Attempts, &a, &j.LastError, &c, &u); err != nil {
			return nil, err
		}
		j.AvailableAt, _ = time.Parse(time.RFC3339, a)
		j.CreatedAt, _ = time.Parse(time.RFC3339, c)
		j.UpdatedAt, _ = time.Parse(time.RFC3339, u)
		out = append(out, j)
	}
	return out, rows.Err()
}
