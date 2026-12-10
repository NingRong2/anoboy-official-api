package ratelimit

import (
	"testing"
	"time"
)

func TestLimiterBurstMinuteDayAndCooldown(t *testing.T) {
	now := time.Date(2026, 12, 10, 10, 0, 0, 0, time.UTC)
	l := New(Policy{
		Burst10s:        3,
		PerMinute:       5,
		PerDay:          8,
		StrikeThreshold: 2,
		Cooldown:        60 * time.Second,
	})
	defer l.Close()
	l.nowFunc = func() time.Time { return now }

	// First 3 requests within 10s succeed
	for i := 0; i < 3; i++ {
		res := l.Allow("1.2.3.4")
		if !res.Allowed {
			t.Fatalf("expected request %d to be allowed, got reason=%s", i+1, res.Reason)
		}
	}

	// 4th request within 10s hits burst limit (strike 1)
	res := l.Allow("1.2.3.4")
	if res.Allowed || res.Reason != "burst_limit_exceeded_max_10_requests_per_10s" {
		t.Fatalf("expected burst limit rejection, got allowed=%v reason=%s", res.Allowed, res.Reason)
	}

	// 5th request within 10s hits burst limit again (strike 2 -> triggers cooldown)
	res = l.Allow("1.2.3.4")
	if res.Allowed {
		t.Fatalf("expected second burst rejection")
	}

	// Next request after 15s is still blocked by 60s cooldown
	now = now.Add(15 * time.Second)
	res = l.Allow("1.2.3.4")
	if res.Allowed || res.Reason != "temporary_cooldown_due_to_repeated_rate_limit_violations" {
		t.Fatalf("expected cooldown block, got allowed=%v reason=%s", res.Allowed, res.Reason)
	}

	// Advance past cooldown & minute window; daily limit still tracks earlier 3 hits
	now = now.Add(65 * time.Second)
	for i := 0; i < 5; i++ {
		if i == 3 {
			now = now.Add(11 * time.Second) // stay under burst
		}
		res = l.Allow("1.2.3.4")
		if !res.Allowed {
			t.Fatalf("expected post-cooldown request %d allowed, got %s", i+1, res.Reason)
		}
	}

	// Now 8/8 daily quota used; next request after 1 minute must hit daily quota
	now = now.Add(65 * time.Second)
	res = l.Allow("1.2.3.4")
	if res.Allowed || res.Reason != "daily_fair_use_quota_exceeded" {
		t.Fatalf("expected daily quota exceeded, got allowed=%v reason=%s", res.Allowed, res.Reason)
	}
}
