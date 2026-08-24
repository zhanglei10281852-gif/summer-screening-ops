package worker

import (
	"context"

	"github.com/zhanglei10281852-gif/summer-screening-ops/internal/domain"
)

type JobHandler func(context.Context, domain.Job) error

type HandlerRegistry map[string]JobHandler

func (r HandlerRegistry) Dispatch(ctx context.Context, job domain.Job) (bool, error) {
	handler, registered := r[job.Kind]
	if !registered {
		return false, nil
	}
	return true, handler(ctx, job)
}
