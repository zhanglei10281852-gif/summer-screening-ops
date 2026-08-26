package repository

import (
	"context"
	"database/sql"
	"github.com/zhanglei10281852-gif/summer-screening-ops/internal/domain"
	"time"
)

type AuditQueryRepo struct{ DB *sql.DB }

func (r AuditQueryRepo) ByEntity(ctx context.Context, entityType, entityID string, limit int) ([]domain.AuditEvent, error) {
	if limit <= 0 || limit > 100 {
		limit = 20
	}
	rows, err := r.DB.QueryContext(ctx, "SELECT id,COALESCE(actor_id,''),entity_type,entity_id,action,before_json,after_json,request_id,created_at FROM audit_events WHERE entity_type=? AND entity_id=? ORDER BY created_at DESC LIMIT ?", entityType, entityID, limit)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	items := []domain.AuditEvent{}
	for rows.Next() {
		var event domain.AuditEvent
		var created string
		if err := rows.Scan(&event.ID, &event.ActorID, &event.EntityType, &event.EntityID, &event.Action, &event.BeforeJSON, &event.AfterJSON, &event.RequestID, &created); err != nil {
			return nil, err
		}
		event.CreatedAt, _ = time.Parse(time.RFC3339, created)
		items = append(items, event)
	}
	return items, rows.Err()
}
