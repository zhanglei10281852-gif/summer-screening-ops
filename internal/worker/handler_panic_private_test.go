package worker

import (
	"context"
	"errors"
	"testing"

	"github.com/zhanglei10281852-gif/summer-screening-ops/internal/domain"
)

func TestRegisteredHandlerPanicBecomesJobError(t *testing.T) {
	w := Worker{Handlers: HandlerRegistry{
		"partner.notify": func(context.Context, domain.Job) error {
			panic("partner SDK disconnected")
		},
	}}
	deferredCompleted := false
	defer func() {
		if recovered := recover(); recovered != nil {
			t.Fatalf("handler panic escaped worker boundary: %v", recovered)
		}
		if !deferredCompleted {
			t.Fatal("worker did not return a handler error")
		}
	}()
	err := w.process(context.Background(), domain.Job{ID: "job-notify", Kind: "partner.notify"})
	deferredCompleted = true
	if err == nil || errors.Is(err, context.Canceled) {
		t.Fatalf("handler error=%v", err)
	}
}
