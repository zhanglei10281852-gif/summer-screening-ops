package repository

import (
	"context"
	"database/sql"
	"fmt"
	"github.com/zhanglei10281852-gif/summer-screening-ops/internal/domain"
	"time"
)

type SessionRepo struct{ DB *sql.DB }

func (r SessionRepo) Create(ctx context.Context, id, userID, tokenHash string, expires time.Time) error {
	_, err := r.DB.ExecContext(ctx, "INSERT INTO sessions(id,user_id,token_hash,expires_at,created_at) VALUES(?,?,?,?,?)", id, userID, tokenHash, expires.UTC().Format(time.RFC3339), time.Now().UTC().Format(time.RFC3339))
	return err
}
func (r SessionRepo) Resolve(ctx context.Context, tokenHash string, now time.Time) (domain.Session, error) {
	var s domain.Session
	var expires, created string
	var revoked sql.NullString
	err := r.DB.QueryRowContext(ctx, "SELECT id,user_id,expires_at,revoked_at,created_at FROM sessions WHERE token_hash=?", tokenHash).Scan(&s.ID, &s.UserID, &expires, &revoked, &created)
	if err == sql.ErrNoRows {
		return s, domain.ErrUnauthorized
	}
	if err != nil {
		return s, fmt.Errorf("resolve session: %w", err)
	}
	s.ExpiresAt, err = time.Parse(time.RFC3339, expires)
	if err != nil {
		return s, err
	}
	s.CreatedAt, err = time.Parse(time.RFC3339, created)
	if err != nil {
		return s, err
	}
	if revoked.Valid {
		t, _ := time.Parse(time.RFC3339, revoked.String)
		s.RevokedAt = &t
		return s, domain.ErrUnauthorized
	}
	if !now.Before(s.ExpiresAt) {
		return s, domain.ErrExpired
	}
	return s, nil
}
func (r SessionRepo) Revoke(ctx context.Context, tokenHash string, now time.Time) error {
	_, err := r.DB.ExecContext(ctx, "UPDATE sessions SET revoked_at=? WHERE token_hash=? AND revoked_at IS NULL", now.UTC().Format(time.RFC3339), tokenHash)
	return err
}
func (r SessionRepo) RevokeForUser(ctx context.Context, userID string, now time.Time) (int64, error) {
	return revokeForUser(ctx, r.DB, userID, now)
}

func (r SessionRepo) RevokeForUserTx(ctx context.Context, tx *sql.Tx, userID string, now time.Time) (int64, error) {
	return revokeForUser(ctx, tx, userID, now)
}

func revokeForUser(ctx context.Context, q execCtx, userID string, now time.Time) (int64, error) {
	res, err := q.ExecContext(ctx, "UPDATE sessions SET revoked_at=? WHERE user_id=? AND revoked_at IS NULL", now.UTC().Format(time.RFC3339), userID)
	if err != nil {
		return 0, err
	}
	return res.RowsAffected()
}
func (r SessionRepo) PurgeExpired(ctx context.Context, now time.Time) (int64, error) {
	res, err := r.DB.ExecContext(ctx, "DELETE FROM sessions WHERE expires_at<? OR revoked_at<?", now.UTC().Format(time.RFC3339), now.Add(-24*time.Hour).UTC().Format(time.RFC3339))
	if err != nil {
		return 0, err
	}
	return res.RowsAffected()
}
