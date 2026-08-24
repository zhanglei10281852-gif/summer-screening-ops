package repository

import (
	"context"
	"database/sql"
	"github.com/zhanglei10281852-gif/summer-screening-ops/internal/domain"
	"time"
)

type ReferenceRepo struct{ DB *sql.DB }

func (r ReferenceRepo) Territories(ctx context.Context) ([]domain.Territory, error) {
	rows, err := r.DB.QueryContext(ctx, "SELECT id,code,name,timezone,active FROM territories WHERE active=1 ORDER BY name")
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := []domain.Territory{}
	for rows.Next() {
		var t domain.Territory
		var active int
		if err := rows.Scan(&t.ID, &t.Code, &t.Name, &t.Timezone, &active); err != nil {
			return nil, err
		}
		t.Active = active == 1
		out = append(out, t)
	}
	return out, rows.Err()
}
func (r ReferenceRepo) Partners(ctx context.Context) ([]domain.Partner, error) {
	rows, err := r.DB.QueryContext(ctx, "SELECT id,name,partner_type,contact_email,active,created_at FROM partners WHERE active=1 ORDER BY name")
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := []domain.Partner{}
	for rows.Next() {
		var p domain.Partner
		var active int
		var created string
		if err := rows.Scan(&p.ID, &p.Name, &p.PartnerType, &p.ContactEmail, &active, &created); err != nil {
			return nil, err
		}
		p.Active = active == 1
		p.CreatedAt, _ = timeParse(created)
		out = append(out, p)
	}
	return out, rows.Err()
}
func timeParse(value string) (t time.Time, err error) { return time.Parse(time.RFC3339, value) }
