package service

import (
	"github.com/zhanglei10281852-gif/summer-screening-ops/internal/domain"
	"testing"
	"time"
)

func TestValidationHelpers(t *testing.T) {
	if validateEmail("planner@example.com") != nil {
		t.Fatal("valid email rejected")
	}
	for _, email := range []string{"", "@example.com", "a@"} {
		if validateEmail(email) == nil {
			t.Fatal(email)
		}
	}
	start := time.Now().UTC()
	if _, _, err := parseWindowTimes(start.Format(time.RFC3339), start.Add(time.Hour).Format(time.RFC3339)); err != nil {
		t.Fatal(err)
	}
	if _, _, err := parseWindowTimes("bad", "bad"); err == nil {
		t.Fatal("bad time accepted")
	}
	if limit, offset := ensurePositivePage(0, -1); limit != 20 || offset != 0 {
		t.Fatal(limit, offset)
	}
	if _, ok := domain.CanTransition(domain.PlanDraft, domain.PlanSubmitted), true; !ok {
		t.Fatal("unreachable")
	}
}
