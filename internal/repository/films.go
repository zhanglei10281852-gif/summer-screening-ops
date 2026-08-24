package repository

import (
	"context"
	"database/sql"
	"fmt"
	"github.com/zhanglei10281852-gif/summer-screening-ops/internal/domain"
	"time"
)

type FilmRepo struct{ DB *sql.DB }

func (r FilmRepo) Create(ctx context.Context, f domain.Film) error {
	_, err := r.DB.ExecContext(ctx, "INSERT INTO films(id,title,original_title,runtime_minutes,classification,status,created_by,created_at,updated_at) VALUES(?,?,?,?,?,?,?,?,?)", f.ID, f.Title, f.OriginalTitle, f.RuntimeMinutes, f.Classification, f.Status, f.CreatedBy, f.CreatedAt.Format(time.RFC3339), f.UpdatedAt.Format(time.RFC3339))
	return err
}
func (r FilmRepo) Get(ctx context.Context, id string) (domain.Film, error) {
	var f domain.Film
	var created, updated string
	err := r.DB.QueryRowContext(ctx, "SELECT id,title,original_title,runtime_minutes,classification,status,created_by,created_at,updated_at FROM films WHERE id=?", id).Scan(&f.ID, &f.Title, &f.OriginalTitle, &f.RuntimeMinutes, &f.Classification, &f.Status, &f.CreatedBy, &created, &updated)
	if err == sql.ErrNoRows {
		return f, domain.ErrNotFound
	}
	if err != nil {
		return f, fmt.Errorf("get film: %w", err)
	}
	f.CreatedAt, _ = time.Parse(time.RFC3339, created)
	f.UpdatedAt, _ = time.Parse(time.RFC3339, updated)
	return f, nil
}
func (r FilmRepo) List(ctx context.Context, limit, offset int) ([]domain.Film, error) {
	rows, err := r.DB.QueryContext(ctx, "SELECT id,title,original_title,runtime_minutes,classification,status,created_by,created_at,updated_at FROM films ORDER BY created_at DESC LIMIT ? OFFSET ?", limit, offset)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := []domain.Film{}
	for rows.Next() {
		var f domain.Film
		var c, u string
		if err := rows.Scan(&f.ID, &f.Title, &f.OriginalTitle, &f.RuntimeMinutes, &f.Classification, &f.Status, &f.CreatedBy, &c, &u); err != nil {
			return nil, err
		}
		f.CreatedAt, _ = time.Parse(time.RFC3339, c)
		f.UpdatedAt, _ = time.Parse(time.RFC3339, u)
		out = append(out, f)
	}
	return out, rows.Err()
}
