package worker

import (
	"context"
	"sync/atomic"
	"time"
)

type Heartbeat struct{ last atomic.Int64 }

func (h *Heartbeat) Touch() { h.last.Store(time.Now().UnixNano()) }
func (h *Heartbeat) Age() time.Duration {
	value := h.last.Load()
	if value == 0 {
		return time.Duration(1<<63 - 1)
	}
	return time.Since(time.Unix(0, value))
}
func (h *Heartbeat) Wait(ctx context.Context, interval time.Duration) {
	ticker := time.NewTicker(interval)
	defer ticker.Stop()
	for {
		select {
		case <-ctx.Done():
			return
		case <-ticker.C:
			h.Touch()
		}
	}
}
