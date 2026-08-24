package service

import (
	"github.com/zhanglei10281852-gif/summer-screening-ops/internal/domain"
	"testing"
	"time"
)

func TestConflictServiceEmptyDatabase(t *testing.T) {
	s := setup(t)
	conflict := ConflictService{DB: s.plans.Plans.DB}
	start := time.Now().UTC()
	if err := conflict.CheckWindow(s.ctx, "territory-cn", start, start.Add(time.Hour), ""); err != nil {
		t.Fatal(err)
	}
	_ = domain.ErrConflict
}
