package service

import (
	"context"
	"database/sql"
	"fmt"
)

type ReportService struct{ DB *sql.DB }

func (s ReportService) StatusCounts(ctx context.Context) (map[string]int, error) {
	rows, err := s.DB.QueryContext(ctx, "SELECT status,COUNT(*) FROM release_plans GROUP BY status")
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := map[string]int{}
	for rows.Next() {
		var status string
		var count int
		if err := rows.Scan(&status, &count); err != nil {
			return nil, err
		}
		out[status] = count
	}
	return out, rows.Err()
}
func (s ReportService) CapacityByChannel(ctx context.Context) (map[string]int, error) {
	rows, err := s.DB.QueryContext(ctx, "SELECT channel,COALESCE(SUM(capacity),0) FROM release_windows WHERE state!='cancelled' GROUP BY channel")
	if err != nil {
		return nil, fmt.Errorf("capacity report: %w", err)
	}
	defer rows.Close()
	out := map[string]int{}
	for rows.Next() {
		var channel string
		var capacity int
		if err := rows.Scan(&channel, &capacity); err != nil {
			return nil, err
		}
		out[channel] = capacity
	}
	return out, rows.Err()
}
