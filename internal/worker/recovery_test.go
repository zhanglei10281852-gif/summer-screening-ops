package worker

import (
	"testing"
	"time"
)

func TestRecoveryEmpty(t *testing.T) {
	w, ctx, database := workerFixture(t)
	recovery := Recovery{DB: database.SQL}
	n, err := recovery.ResetExpiredLeases(ctx, time.Now())
	if err != nil || n != 0 {
		t.Fatalf("n=%d err=%v", n, err)
	}
	_ = w
}
