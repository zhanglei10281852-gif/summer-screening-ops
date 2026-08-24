package repository

import (
	"context"
	"database/sql"
	"time"
)

type QueryRepo struct{ DB *sql.DB }

func (r QueryRepo) PlanSummary(ctx context.Context, planID string) (map[string]any, error) {
	var title, territory, partner, status, target string
	var windows int
	err := r.DB.QueryRowContext(ctx, "SELECT f.title,t.name,p.name,r.status,r.target_date,(SELECT COUNT(*) FROM release_windows w WHERE w.plan_id=r.id) FROM release_plans r JOIN films f ON f.id=r.film_id JOIN territories t ON t.id=r.territory_id JOIN partners p ON p.id=r.partner_id WHERE r.id=?", planID).Scan(&title, &territory, &partner, &status, &target, &windows)
	if err != nil {
		return nil, err
	}
	return map[string]any{"film_title": title, "territory": territory, "partner": partner, "status": status, "target_date": target, "windows": windows}, nil
}
func (r QueryRepo) RecentPlans(ctx context.Context, since time.Time) (int, error) {
	var n int
	err := r.DB.QueryRowContext(ctx, "SELECT COUNT(*) FROM release_plans WHERE updated_at>=?", since.UTC().Format(time.RFC3339)).Scan(&n)
	return n, err
}
