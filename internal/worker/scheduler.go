package worker

import (
	"context"
	"time"
)

type Scheduler struct {
	Interval time.Duration
	Tick     func(context.Context, time.Time)
}

func (s Scheduler) Run(ctx context.Context) {
	interval := s.Interval
	if interval <= 0 {
		interval = time.Second
	}
	ticker := time.NewTicker(interval)
	defer ticker.Stop()
	for {
		select {
		case <-ctx.Done():
			return
		case now := <-ticker.C:
			if s.Tick != nil {
				s.Tick(ctx, now)
			}
		}
	}
}
