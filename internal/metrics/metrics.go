package metrics

import (
	"sync/atomic"
	"time"
)

type Registry struct {
	Requests atomic.Uint64
	Errors   atomic.Uint64
	Jobs     atomic.Uint64
	Started  time.Time
}

func New() *Registry { return &Registry{Started: time.Now().UTC()} }
func (r *Registry) Snapshot() map[string]any {
	return map[string]any{"requests": r.Requests.Load(), "errors": r.Errors.Load(), "jobs": r.Jobs.Load(), "uptime_seconds": int(time.Since(r.Started).Seconds())}
}
