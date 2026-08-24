package domain

import "fmt"

func CanTransition(from, to PlanStatus) bool {
	switch from {
	case PlanDraft:
		return to == PlanSubmitted
	case PlanSubmitted:
		return to == PlanApproved || to == PlanRejected
	default:
		return false
	}
}
func ValidateWindow(w WindowInput) error {
	if w.Channel != ChannelCinema && w.Channel != ChannelFestival && w.Channel != ChannelStreaming {
		return fmt.Errorf("%w: unsupported channel", ErrValidation)
	}
	if w.Capacity <= 0 {
		return fmt.Errorf("%w: capacity must be positive", ErrValidation)
	}
	return nil
}
