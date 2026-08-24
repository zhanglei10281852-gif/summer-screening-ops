package service

import (
	"context"
	"database/sql"
	"fmt"
	"github.com/zhanglei10281852-gif/summer-screening-ops/internal/domain"
	"time"
)

type ConflictService struct{ DB *sql.DB }

func (s ConflictService) CheckWindow(ctx context.Context, territoryID string, start, end time.Time, excludePlan string) error {
	var count int
	err := s.DB.QueryRowContext(ctx, `SELECT COUNT(*) FROM release_windows w JOIN release_plans p ON p.id=w.plan_id WHERE p.territory_id=? AND p.id<>? AND w.state IN ('reserved','confirmed') AND w.starts_at<? AND w.ends_at>?`, territoryID, excludePlan, end.UTC().Format(time.RFC3339), start.UTC().Format(time.RFC3339)).Scan(&count)
	if err != nil {
		return fmt.Errorf("check release conflict: %w", err)
	}
	if count > 0 {
		return fmt.Errorf("%w: release window overlaps in territory", domain.ErrConflict)
	}
	return nil
}
