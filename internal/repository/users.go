package repository

import (
	"context"
	"database/sql"
	"fmt"
	"github.com/zhanglei10281852-gif/summer-screening-ops/internal/domain"
	"time"
)

type UserRepo struct{ DB *sql.DB }

func (r UserRepo) FindByEmail(ctx context.Context, email string) (domain.User, string, error) {
	var u domain.User
	var hash string
	var active int
	var created string
	err := r.DB.QueryRowContext(ctx, "SELECT id,email,name,password_hash,role,active,created_at FROM users WHERE email=?", email).Scan(&u.ID, &u.Email, &u.Name, &hash, &u.Role, &active, &created)
	if err == sql.ErrNoRows {
		return u, "", domain.ErrNotFound
	}
	if err != nil {
		return u, "", fmt.Errorf("find user: %w", err)
	}
	u.Active = active == 1
	u.CreatedAt, err = time.Parse(time.RFC3339, created)
	return u, hash, err
}
func (r UserRepo) FindByID(ctx context.Context, id string) (domain.User, error) {
	var u domain.User
	var active int
	var created string
	err := r.DB.QueryRowContext(ctx, "SELECT id,email,name,role,active,created_at FROM users WHERE id=?", id).Scan(&u.ID, &u.Email, &u.Name, &u.Role, &active, &created)
	if err == sql.ErrNoRows {
		return u, domain.ErrNotFound
	}
	if err != nil {
		return u, fmt.Errorf("find user: %w", err)
	}
	u.Active = active == 1
	u.CreatedAt, err = time.Parse(time.RFC3339, created)
	return u, err
}
func (r UserRepo) SetActive(ctx context.Context, id string, active bool) error {
	value := 0
	if active {
		value = 1
	}
	_, err := r.DB.ExecContext(ctx, "UPDATE users SET active=? WHERE id=?", value, id)
	return err
}
func (r UserRepo) EnsureDefaults(ctx context.Context, passwordHash string) error {
	now := time.Now().UTC().Format(time.RFC3339)
	_, err := r.DB.ExecContext(ctx, "INSERT OR IGNORE INTO users(id,email,name,password_hash,role,created_at) VALUES(?,?,?,?,?,?)", "user-planner", "planner@example.com", "Release Planner", passwordHash, "planner", now)
	if err != nil {
		return err
	}
	_, err = r.DB.ExecContext(ctx, "INSERT OR IGNORE INTO users(id,email,name,password_hash,role,created_at) VALUES(?,?,?,?,?,?)", "user-reviewer", "reviewer@example.com", "Release Reviewer", passwordHash, "reviewer", now)
	return err
}
