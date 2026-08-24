package domain

import (
	"testing"
	"time"
)

func TestDomainConstantsAndWindow(t *testing.T) {
	if PlanDraft == PlanApproved || RolePlanner == RoleReviewer {
		t.Fatal("constants overlap")
	}
	w := Window{Channel: ChannelCinema, StartsAt: time.Now(), EndsAt: time.Now().Add(time.Hour), Capacity: 10}
	if !w.EndsAt.After(w.StartsAt) || w.Capacity != 10 {
		t.Fatal(w)
	}
}
