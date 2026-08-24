package audit

import (
	"context"
	"database/sql"
	"encoding/json"
	"fmt"
	"time"
)

type Recorder struct{ DB *sql.DB }
type Event struct {
	ActorID, EntityType, EntityID, Action, RequestID string
	Before, After                                    any
}

func (r Recorder) Record(ctx context.Context, e Event) error {
	before, _ := json.Marshal(e.Before)
	after, _ := json.Marshal(e.After)
	_, err := r.DB.ExecContext(ctx, "INSERT INTO audit_events(id,actor_id,entity_type,entity_id,action,before_json,after_json,request_id,created_at) VALUES(?,?,?,?,?,?,?,?,?)", fmt.Sprintf("audit-%d", time.Now().UnixNano()), e.ActorID, e.EntityType, e.EntityID, e.Action, string(before), string(after), e.RequestID, time.Now().UTC().Format(time.RFC3339))
	return err
}
func (r Recorder) Recent(ctx context.Context, limit int) ([]map[string]any, error) {
	rows, err := r.DB.QueryContext(ctx, "SELECT id,actor_id,entity_type,entity_id,action,request_id,created_at FROM audit_events ORDER BY created_at DESC LIMIT ?", limit)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := []map[string]any{}
	for rows.Next() {
		var id, actor, typ, eid, action, req, created string
		if err := rows.Scan(&id, &actor, &typ, &eid, &action, &req, &created); err != nil {
			return nil, err
		}
		out = append(out, map[string]any{"id": id, "actor_id": actor, "entity_type": typ, "entity_id": eid, "action": action, "request_id": req, "created_at": created})
	}
	return out, rows.Err()
}
