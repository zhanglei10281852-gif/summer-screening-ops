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
	rows, err := conn.QueryContext(ctx, "PRAGMA table_info(outbox_jobs)")
	if err != nil {
		return fmt.Errorf("inspect outbox schema: %w", err)
	}
	defer rows.Close()
	hasDeliveryKey := false
	for rows.Next() {
		var cid, notNull, primaryKey int
		var name, dataType string
		var defaultValue any
		if err := rows.Scan(&cid, &name, &dataType, &notNull, &defaultValue, &primaryKey); err != nil {
			return fmt.Errorf("scan outbox schema: %w", err)
		}
		hasDeliveryKey = hasDeliveryKey || name == "delivery_key"
	}
	if err := rows.Err(); err != nil {
		return fmt.Errorf("inspect outbox schema rows: %w", err)
	}
	if !hasDeliveryKey {
		return fmt.Errorf("database schema missing outbox_jobs.delivery_key")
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
