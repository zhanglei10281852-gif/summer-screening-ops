package service

import (
	"fmt"
	"github.com/zhanglei10281852-gif/summer-screening-ops/internal/domain"
	"strings"
	"time"
)

func validateEmail(email string) error {
	if !strings.Contains(email, "@") || strings.HasPrefix(email, "@") || strings.HasSuffix(email, "@") {
		return fmt.Errorf("%w: invalid email", domain.ErrValidation)
	}
	return nil
}
func parseWindowTimes(start, end string) (time.Time, time.Time, error) {
	s, err := time.Parse(time.RFC3339, start)
	if err != nil {
		return time.Time{}, time.Time{}, fmt.Errorf("%w: start time", domain.ErrValidation)
	}
	e, err := time.Parse(time.RFC3339, end)
	if err != nil || !e.After(s) {
		return time.Time{}, time.Time{}, fmt.Errorf("%w: end time", domain.ErrValidation)
	}
	return s, e, nil
}
func ensurePositivePage(limit, offset int) (int, int) {
	if limit <= 0 {
		limit = 20
	}
	if limit > 100 {
		limit = 100
	}
	if offset < 0 {
		offset = 0
	}
	return limit, offset
}
