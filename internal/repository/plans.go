package repository

import (
	"context"
	"database/sql"
	"encoding/json"
	"fmt"
	"github.com/zhanglei10281852-gif/summer-screening-ops/internal/domain"
	"time"
)

type PlanRepo struct{ DB *sql.DB }

func (r PlanRepo) Get(ctx context.Context, id string) (domain.ReleasePlan, error) {
	return scanPlan(ctx, r.DB, "SELECT id,film_id,territory_id,partner_id,status,target_date,notes,version,idempotency_key,created_by,COALESCE(reviewed_by,''),created_at,updated_at FROM release_plans WHERE id=?", id)
}
func scanPlan(ctx context.Context, q interface {
	QueryRowContext(context.Context, string, ...any) *sql.Row
}, query string, args ...any) (domain.ReleasePlan, error) {
	var p domain.ReleasePlan
	var target, created, updated string
	err := q.QueryRowContext(ctx, query, args...).Scan(&p.ID, &p.FilmID, &p.TerritoryID, &p.PartnerID, &p.Status, &target, &p.Notes, &p.Version, &p.IdempotencyKey, &p.CreatedBy, &p.ReviewedBy, &created, &updated)
	if err == sql.ErrNoRows {
		return p, domain.ErrNotFound
	}
	if err != nil {
		return p, fmt.Errorf("get plan: %w", err)
	}
	p.TargetDate, _ = time.Parse("2006-01-02", target)
	p.CreatedAt, _ = time.Parse(time.RFC3339, created)
	p.UpdatedAt, _ = time.Parse(time.RFC3339, updated)
	return p, nil
}
func (r PlanRepo) List(ctx context.Context, status string, limit, offset int) ([]domain.ReleasePlan, error) {
	query := "SELECT id,film_id,territory_id,partner_id,status,target_date,notes,version,idempotency_key,created_by,COALESCE(reviewed_by,''),created_at,updated_at FROM release_plans"
	args := []any{}
	if status != "" {
		query += " WHERE status=?"
		args = append(args, status)
	}
	query += " ORDER BY updated_at DESC LIMIT ? OFFSET ?"
	args = append(args, limit, offset)
	rows, err := r.DB.QueryContext(ctx, query, args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := []domain.ReleasePlan{}
	for rows.Next() {
		var p domain.ReleasePlan
		var target, created, updated string
		if err := rows.Scan(&p.ID, &p.FilmID, &p.TerritoryID, &p.PartnerID, &p.Status, &target, &p.Notes, &p.Version, &p.IdempotencyKey, &p.CreatedBy, &p.ReviewedBy, &created, &updated); err != nil {
			return nil, err
		}
		p.TargetDate, _ = time.Parse("2006-01-02", target)
		p.CreatedAt, _ = time.Parse(time.RFC3339, created)
		p.UpdatedAt, _ = time.Parse(time.RFC3339, updated)
		out = append(out, p)
	}
	return out, rows.Err()
}
// persistPlan inserts a release plan together with its windows, audit event and
// outbox job against an already-open transaction. stamp and index keep the
// generated audit and outbox identifiers unique across every plan in a batch.
func persistPlan(ctx context.Context, tx *sql.Tx, p domain.ReleasePlan, actorID, requestID string, stamp int64, index int) error {
	now := p.CreatedAt.Format(time.RFC3339)
	if _, err := tx.ExecContext(ctx, "INSERT INTO release_plans(id,film_id,territory_id,partner_id,status,target_date,notes,version,idempotency_key,created_by,created_at,updated_at) VALUES(?,?,?,?,?,?,?,?,?,?,?,?)", p.ID, p.FilmID, p.TerritoryID, p.PartnerID, p.Status, p.TargetDate.Format("2006-01-02"), p.Notes, p.Version, p.IdempotencyKey, p.CreatedBy, now, now); err != nil {
		return fmt.Errorf("insert plan: %w", err)
	}
	for _, w := range p.Windows {
		if _, err := tx.ExecContext(ctx, "INSERT INTO release_windows(id,plan_id,channel,starts_at,ends_at,capacity,state,created_at) VALUES(?,?,?,?,?,?,?,?)", w.ID, p.ID, w.Channel, w.StartsAt.Format(time.RFC3339), w.EndsAt.Format(time.RFC3339), w.Capacity, w.State, w.CreatedAt.Format(time.RFC3339)); err != nil {
			return fmt.Errorf("insert window: %w", err)
		}
	}
	before := "{}"
	after, _ := json.Marshal(p)
	if _, err := tx.ExecContext(ctx, "INSERT INTO audit_events(id,actor_id,entity_type,entity_id,action,before_json,after_json,request_id,created_at) VALUES(?,?,?,?,?,?,?,?,?)", fmt.Sprintf("audit-%d-%d", stamp, index), actorID, "release_plan", p.ID, "created", before, string(after), requestID, now); err != nil {
		return fmt.Errorf("insert audit: %w", err)
	}
	payload := fmt.Sprintf(`{"plan_id":%q}`, p.ID)
	if _, err := tx.ExecContext(ctx, "INSERT INTO outbox_jobs(id,kind,payload_json,status,available_at,created_at,updated_at) VALUES(?,?,?,?,?,?,?)", fmt.Sprintf("job-%d-%d", stamp, index), "plan.created", payload, "pending", now, now, now); err != nil {
		return fmt.Errorf("insert job: %w", err)
	}
	return nil
}
func (r PlanRepo) CreateWithRelations(ctx context.Context, p domain.ReleasePlan, actorID, requestID string) error {
	return withTransaction(ctx, r.DB, func(tx *sql.Tx) error {
		return persistPlan(ctx, tx, p, actorID, requestID, p.CreatedAt.UnixNano(), 0)
	})
}
// CreateBatchWithRelations persists every plan, window, audit event and
// outbox job in a single transaction so the batch is all-or-nothing: any
// insert failure rolls back the whole batch and leaves nothing behind.
func (r PlanRepo) CreateBatchWithRelations(ctx context.Context, plans []domain.ReleasePlan, actorID, requestID string) error {
	return withTransaction(ctx, r.DB, func(tx *sql.Tx) error {
		for i, p := range plans {
			if err := persistPlan(ctx, tx, p, actorID, requestID, p.CreatedAt.UnixNano(), i); err != nil {
				return err
			}
		}
		return nil
	})
}
func (r PlanRepo) Transition(ctx context.Context, id string, from, to domain.PlanStatus, reviewerID string, version int, requestID string) (domain.ReleasePlan, error) {
	tx, err := r.DB.BeginTx(ctx, nil)
	if err != nil {
		return domain.ReleasePlan{}, err
	}
	defer tx.Rollback()
	now := time.Now().UTC().Format(time.RFC3339)
	res, err := tx.ExecContext(ctx, "UPDATE release_plans SET status=?,reviewed_by=?,version=version+1,updated_at=? WHERE id=? AND status=? AND version=?", to, reviewerID, now, id, from, version)
	if err != nil {
		return domain.ReleasePlan{}, err
	}
	n, _ := res.RowsAffected()
	if n != 1 {
		return domain.ReleasePlan{}, domain.ErrConflict
	}
	var p domain.ReleasePlan
	var target, created, updated string
	if err = tx.QueryRowContext(ctx, "SELECT id,film_id,territory_id,partner_id,status,target_date,notes,version,idempotency_key,created_by,COALESCE(reviewed_by,''),created_at,updated_at FROM release_plans WHERE id=?", id).Scan(&p.ID, &p.FilmID, &p.TerritoryID, &p.PartnerID, &p.Status, &target, &p.Notes, &p.Version, &p.IdempotencyKey, &p.CreatedBy, &p.ReviewedBy, &created, &updated); err != nil {
		return p, err
	}
	p.TargetDate, _ = time.Parse("2006-01-02", target)
	p.CreatedAt, _ = time.Parse(time.RFC3339, created)
	p.UpdatedAt, _ = time.Parse(time.RFC3339, updated)
	after, _ := json.Marshal(p)
	if _, err = tx.ExecContext(ctx, "INSERT INTO audit_events(id,actor_id,entity_type,entity_id,action,before_json,after_json,request_id,created_at) VALUES(?,?,?,?,?,?,?,?,?)", newID("audit"), reviewerID, "release_plan", id, string(to), "{}", string(after), requestID, now); err != nil {
		return p, err
	}
	if err = tx.Commit(); err != nil {
		return p, err
	}
	return p, nil
}
func (r PlanRepo) Windows(ctx context.Context, planID string) ([]domain.Window, error) {
	rows, err := r.DB.QueryContext(ctx, "SELECT id,plan_id,channel,starts_at,ends_at,capacity,state,created_at FROM release_windows WHERE plan_id=? ORDER BY starts_at", planID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := []domain.Window{}
	for rows.Next() {
		var w domain.Window
		var s, e, c string
		if err := rows.Scan(&w.ID, &w.PlanID, &w.Channel, &s, &e, &w.Capacity, &w.State, &c); err != nil {
			return nil, err
		}
		w.StartsAt, _ = time.Parse(time.RFC3339, s)
		w.EndsAt, _ = time.Parse(time.RFC3339, e)
		w.CreatedAt, _ = time.Parse(time.RFC3339, c)
		out = append(out, w)
	}
	return out, rows.Err()
}
func newID(prefix string) string { return fmt.Sprintf("%s-%d", prefix, time.Now().UnixNano()) }
