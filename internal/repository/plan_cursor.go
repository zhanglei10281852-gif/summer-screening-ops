package repository

import (
	"context"
	"database/sql"
	"fmt"
	"time"

	"github.com/zhanglei10281852-gif/summer-screening-ops/internal/domain"
)

type PlanCursor struct {
	rows *sql.Rows
}

func (r PlanRepo) OpenCursor(ctx context.Context, status string, offset int) (*PlanCursor, error) {
	query := "SELECT id,film_id,territory_id,partner_id,status,target_date,notes,version,idempotency_key,created_by,COALESCE(reviewed_by,''),created_at,updated_at FROM release_plans"
	args := []any{}
	if status != "" {
		query += " WHERE status=?"
		args = append(args, status)
	}
	query += " ORDER BY updated_at DESC LIMIT -1 OFFSET ?"
	args = append(args, offset)
	rows, err := r.DB.QueryContext(ctx, query, args...)
	if err != nil {
		return nil, fmt.Errorf("open plan cursor: %w", err)
	}
	return &PlanCursor{rows: rows}, nil
}

func (c *PlanCursor) Next() (domain.ReleasePlan, bool, error) {
	if !c.rows.Next() {
		return domain.ReleasePlan{}, false, c.rows.Err()
	}
	var plan domain.ReleasePlan
	var target, created, updated string
	if err := c.rows.Scan(
		&plan.ID, &plan.FilmID, &plan.TerritoryID, &plan.PartnerID,
		&plan.Status, &target, &plan.Notes, &plan.Version, &plan.IdempotencyKey,
		&plan.CreatedBy, &plan.ReviewedBy, &created, &updated,
	); err != nil {
		return domain.ReleasePlan{}, false, fmt.Errorf("scan plan cursor: %w", err)
	}
	plan.TargetDate, _ = time.Parse("2006-01-02", target)
	plan.CreatedAt, _ = time.Parse(time.RFC3339, created)
	plan.UpdatedAt, _ = time.Parse(time.RFC3339, updated)
	return plan, true, nil
}

func (c *PlanCursor) Close() error {
	return c.rows.Close()
}
