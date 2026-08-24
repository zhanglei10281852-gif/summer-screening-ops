package service

import (
	"github.com/zhanglei10281852-gif/summer-screening-ops/internal/domain"
	"testing"
)

func TestPlanSerialization(t *testing.T) {
	p := domain.ReleasePlan{ID: "p", FilmID: "f", Status: domain.PlanDraft, Version: 2}
	data, err := PlanJSON(p)
	if err != nil {
		t.Fatal(err)
	}
	decoded, err := DecodePlan(data)
	if err != nil {
		t.Fatal(err)
	}
	if decoded.ID != p.ID || decoded.Version != 2 {
		t.Fatalf("decoded=%+v", decoded)
	}
}
