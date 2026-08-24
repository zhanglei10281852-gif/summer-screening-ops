package worker

import (
	"testing"
	"time"
)

func TestBackoffBoundaries(t *testing.T) {
	if Backoff(1, time.Second) != time.Second {
		t.Fatal("first delay")
	}
	if Backoff(3, time.Second) != 4*time.Second {
		t.Fatal("exponential delay")
	}
	if Backoff(99, time.Hour) > time.Hour {
		t.Fatal("delay exceeded cap")
	}
	if Backoff(0, 0) <= 0 {
		t.Fatal("fallback missing")
	}
}
