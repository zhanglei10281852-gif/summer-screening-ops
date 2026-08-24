package worker

import (
	"context"
	"testing"
	"time"
)

func TestHeartbeat(t *testing.T) {
	h := &Heartbeat{}
	if h.Age() <= 0 {
		t.Fatal("zero heartbeat age")
	}
	h.Touch()
	if h.Age() < 0 {
		t.Fatal("negative age")
	}
	ctx, cancel := context.WithCancel(context.Background())
	done := make(chan struct{})
	go func() { h.Wait(ctx, time.Millisecond); close(done) }()
	time.Sleep(3 * time.Millisecond)
	cancel()
	select {
	case <-done:
	case <-time.After(time.Second):
		t.Fatal("heartbeat wait did not stop")
	}
}
