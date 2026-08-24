package worker

import (
	"context"
	"fmt"

	"github.com/zhanglei10281852-gif/summer-screening-ops/internal/domain"
)

type JobHandler func(context.Context, domain.Job) error

type HandlerRegistry map[string]JobHandler

// PanicError wraps a value recovered from a panicking job handler. Converting
// the panic into an error keeps the failure inside the worker: tick records it
// via Jobs.Fail and routes it through the existing retry and permanent-failure
// flow, so a single bad task can no longer unwind the worker goroutine and
// kill the process.
type PanicError struct{ Recovered any }

func (e *PanicError) Error() string { return fmt.Sprintf("handler panic: %v", e.Recovered) }

func (e *PanicError) Unwrap() error {
	if err, ok := e.Recovered.(error); ok {
		return err
	}
	return nil
}

func (r HandlerRegistry) Dispatch(ctx context.Context, job domain.Job) (handled bool, err error) {
	handler, registered := r[job.Kind]
	if !registered {
		return false, nil
	}
	defer func() {
		if value := recover(); value != nil {
			handled = true
			err = &PanicError{Recovered: value}
		}
	}()
	return true, handler(ctx, job)
}
