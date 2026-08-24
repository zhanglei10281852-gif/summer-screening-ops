package service

import (
	"fmt"
	"github.com/zhanglei10281852-gif/summer-screening-ops/internal/domain"
	"time"
)

func validateTargetDate(value string, now time.Time) error {
	date, err := time.Parse("2006-01-02", value)
	if err != nil {
		return fmt.Errorf("%w: target date", domain.ErrValidation)
	}
	if date.Before(now.UTC().Truncate(24 * time.Hour)) {
		return fmt.Errorf("%w: target date is in the past", domain.ErrValidation)
	}
	return nil
}
func overlaps(aStart, aEnd, bStart, bEnd time.Time) bool {
	return aStart.Before(bEnd) && bStart.Before(aEnd)
}
