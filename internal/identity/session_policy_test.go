package identity

import (
	"testing"
	"time"
)

func TestSessionPolicy(t *testing.T) {
	now := time.Now()
	policy := SessionPolicy{TTL: time.Hour, MaxLifetime: 2 * time.Hour}
	expires := policy.NextExpiry(now)
	if !policy.Valid(now, expires, now) {
		t.Fatal("valid session rejected")
	}
	if policy.Valid(expires, expires, now) {
		t.Fatal("expired session accepted")
	}
	if policy.Valid(now, now.Add(3*time.Hour), now) {
		t.Fatal("max lifetime ignored")
	}
}
