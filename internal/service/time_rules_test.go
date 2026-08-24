package service

import (
	"testing"
	"time"
)

func TestTimeRules(t *testing.T) {
	now := time.Date(2026, 8, 24, 0, 0, 0, 0, time.UTC)
	if err := validateTargetDate("2026-08-25", now); err != nil {
		t.Fatal(err)
	}
	if validateTargetDate("bad", now) == nil {
		t.Fatal("bad date accepted")
	}
	if validateTargetDate("2026-08-23", now) == nil {
		t.Fatal("past date accepted")
	}
	a := now
	b := now.Add(time.Hour)
	if !overlaps(a, b, b.Add(-time.Minute), b.Add(time.Hour)) {
		t.Fatal("overlap missed")
	}
	if overlaps(a, b, b, b.Add(time.Hour)) {
		t.Fatal("touching windows overlap")
	}
}
