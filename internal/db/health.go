package db

import (
	"context"
	"database/sql"
	"fmt"
)

func Health(ctx context.Context, conn *sql.DB) error {
	var value int
	if err := conn.QueryRowContext(ctx, "SELECT 1").Scan(&value); err != nil {
		return fmt.Errorf("database health: %w", err)
	}
	if value != 1 {
		return fmt.Errorf("database health returned %d", value)
	}
	return nil
}
func TableCounts(ctx context.Context, conn *sql.DB) (map[string]int, error) {
	names := []string{"users", "films", "territories", "partners", "release_plans", "release_windows", "audit_events", "outbox_jobs"}
	counts := make(map[string]int, len(names))
	for _, name := range names {
		var count int
		if err := conn.QueryRowContext(ctx, "SELECT COUNT(*) FROM "+name).Scan(&count); err != nil {
			return nil, fmt.Errorf("count %s: %w", name, err)
		}
		counts[name] = count
	}
	return counts, nil
}
