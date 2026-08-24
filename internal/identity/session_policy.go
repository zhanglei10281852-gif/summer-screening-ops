package identity

import "time"

type SessionPolicy struct {
	TTL         time.Duration
	Refreshable bool
	MaxLifetime time.Duration
}

func (p SessionPolicy) Valid(now, expires, created time.Time) bool {
	if !now.Before(expires) {
		return false
	}
	if p.MaxLifetime > 0 && expires.Sub(created) > p.MaxLifetime {
		return false
	}
	return true
}
func (p SessionPolicy) NextExpiry(now time.Time) time.Time {
	ttl := p.TTL
	if ttl <= 0 {
		ttl = 12 * time.Hour
	}
	return now.Add(ttl)
}
