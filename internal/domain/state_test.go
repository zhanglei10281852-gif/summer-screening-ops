package domain

import "testing"

func TestTransitionMatrix(t *testing.T) {
	cases := []struct {
		from, to PlanStatus
		ok       bool
	}{{PlanDraft, PlanSubmitted, true}, {PlanDraft, PlanApproved, false}, {PlanSubmitted, PlanApproved, true}, {PlanSubmitted, PlanRejected, true}, {PlanApproved, PlanSubmitted, false}, {PlanRejected, PlanApproved, false}}
	for _, tc := range cases {
		if got := CanTransition(tc.from, tc.to); got != tc.ok {
			t.Errorf("%s -> %s = %v", tc.from, tc.to, got)
		}
	}
}
func TestValidateWindowChannels(t *testing.T) {
	valid := []WindowInput{{Channel: ChannelCinema, Capacity: 1}, {Channel: ChannelFestival, Capacity: 2}, {Channel: ChannelStreaming, Capacity: 3}}
	for _, w := range valid {
		if err := ValidateWindow(w); err != nil {
			t.Fatal(err)
		}
	}
	invalid := []WindowInput{{Channel: "unknown", Capacity: 1}, {Channel: ChannelCinema, Capacity: 0}}
	for _, w := range invalid {
		if err := ValidateWindow(w); err == nil {
			t.Fatal(w)
		}
	}
}
