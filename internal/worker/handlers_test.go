package worker

import (
	"context"
	"errors"
	"testing"

	"github.com/zhanglei10281852-gif/summer-screening-ops/internal/domain"
)

func TestDispatchUnregisteredKindNotHandled(t *testing.T) {
	r := HandlerRegistry{}
	handled, err := r.Dispatch(context.Background(), domain.Job{Kind: "missing"})
	if handled || err != nil {
		t.Fatalf("handled=%v err=%v", handled, err)
	}
}
func TestDispatchHandlerErrorPropagated(t *testing.T) {
	sentinel := errors.New("boom")
	r := HandlerRegistry{"deliver": func(context.Context, domain.Job) error { return sentinel }}
	handled, err := r.Dispatch(context.Background(), domain.Job{Kind: "deliver"})
	if !handled || !errors.Is(err, sentinel) {
		t.Fatalf("handled=%v err=%v", handled, err)
	}
}
func TestDispatchRecoversPanic(t *testing.T) {
	r := HandlerRegistry{"deliver": func(context.Context, domain.Job) error { panic("sdk blew up") }}
	handled, err := r.Dispatch(context.Background(), domain.Job{Kind: "deliver"})
	if !handled {
		t.Fatal("panicking handler not reported as handled")
	}
	var perr *PanicError
	if !errors.As(err, &perr) {
		t.Fatalf("expected *PanicError, got %v", err)
	}
	if perr.Recovered != "sdk blew up" {
		t.Fatalf("recovered=%v", perr.Recovered)
	}
}
func TestDispatchRecoversPanicErrorValue(t *testing.T) {
	inner := errors.New("typed")
	r := HandlerRegistry{"deliver": func(context.Context, domain.Job) error { panic(inner) }}
	_, err := r.Dispatch(context.Background(), domain.Job{Kind: "deliver"})
	var perr *PanicError
	if !errors.As(err, &perr) {
		t.Fatalf("expected *PanicError, got %v", err)
	}
	if !errors.Is(err, inner) {
		t.Fatalf("panic error did not unwrap to inner cause: %v", err)
	}
}
