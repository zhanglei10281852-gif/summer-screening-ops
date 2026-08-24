package service

import (
	"encoding/json"
	"github.com/zhanglei10281852-gif/summer-screening-ops/internal/domain"
)

func PlanJSON(p domain.ReleasePlan) ([]byte, error) {
	return json.Marshal(struct {
		ID      string            `json:"id"`
		Status  domain.PlanStatus `json:"status"`
		FilmID  string            `json:"film_id"`
		Version int               `json:"version"`
		Windows []domain.Window   `json:"windows"`
	}{p.ID, p.Status, p.FilmID, p.Version, p.Windows})
}
func DecodePlan(data []byte) (domain.ReleasePlan, error) {
	var p domain.ReleasePlan
	err := json.Unmarshal(data, &p)
	return p, err
}
