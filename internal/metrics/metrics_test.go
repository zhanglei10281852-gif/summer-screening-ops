package metrics

import (
	"testing"
	"time"
)

func TestRegistrySnapshot(t *testing.T) {
	r := New()
	r.Requests.Add(4)
	r.Errors.Add(1)
	r.Jobs.Add(2)
	time.Sleep(time.Millisecond)
	out := r.Snapshot()
	if out["requests"] != uint64(4) || out["errors"] != uint64(1) || out["jobs"] != uint64(2) {
		t.Fatal(out)
	}
}
