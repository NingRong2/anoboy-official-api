package ratelimit

import (
	"sync"
	"time"
)

// Policy defines the 3-layer fair-use rate limit rules.
type Policy struct {
	Burst10s        int
	PerMinute       int
	PerDay          int
	StrikeThreshold int
	Cooldown        time.Duration
}

// Result contains the decision and standard rate-limit header values.
type Result struct {
	Allowed         bool
	Reason          string
	RetryAfterSec   int
	LimitMinute     int
	RemainingMinute int
	ResetMinuteUnix int64
	LimitDay        int
	RemainingDay    int
	ResetDayUnix    int64
}

type clientState struct {
	burstHits     []time.Time
	minuteHits    []time.Time
	dayHits       []time.Time
	strikes       []time.Time
	cooldownUntil time.Time
	lastSeen      time.Time
}

// Limiter enforces burst, per-minute, daily quota, and abuse cooldown per IP.
type Limiter struct {
	mu      sync.Mutex
	policy  Policy
	clients map[string]*clientState
	nowFunc func() time.Time
	stopCh  chan struct{}
}

func New(p Policy) *Limiter {
	l := &Limiter{
		policy:  p,
		clients: make(map[string]*clientState),
		nowFunc: time.Now,
		stopCh:  make(chan struct{}),
	}
	go l.cleanupLoop()
	return l
}

// Close stops the background cleanup goroutine.
func (l *Limiter) Close() {
	select {
	case <-l.stopCh:
	default:
		close(l.stopCh)
	}
}

// Allow evaluates a request from ip against all 3 fair-use layers.
func (l *Limiter) Allow(ip string) Result {
	l.mu.Lock()
	defer l.mu.Unlock()

	now := l.nowFunc()
	st, ok := l.clients[ip]
	if !ok {
		st = &clientState{}
		l.clients[ip] = st
	}
	st.lastSeen = now

	// Prune expired timestamps
	st.burstHits = pruneOlderThan(st.burstHits, now.Add(-10*time.Second))
	st.minuteHits = pruneOlderThan(st.minuteHits, now.Add(-time.Minute))
	st.dayHits = pruneOlderThan(st.dayHits, now.Add(-24*time.Hour))
	st.strikes = pruneOlderThan(st.strikes, now.Add(-5*time.Minute))

	resetMin := nextReset(st.minuteHits, time.Minute, now)
	resetDay := nextReset(st.dayHits, 24*time.Hour, now)

	base := Result{
		LimitMinute:     l.policy.PerMinute,
		RemainingMinute: maxInt(0, l.policy.PerMinute-len(st.minuteHits)),
		ResetMinuteUnix: resetMin.Unix(),
		LimitDay:        l.policy.PerDay,
		RemainingDay:    maxInt(0, l.policy.PerDay-len(st.dayHits)),
		ResetDayUnix:    resetDay.Unix(),
	}

	// Layer 0: Active abuse cooldown
	if now.Before(st.cooldownUntil) {
		base.Allowed = false
		base.Reason = "temporary_cooldown_due_to_repeated_rate_limit_violations"
		base.RetryAfterSec = maxInt(1, int(time.Until(st.cooldownUntil).Seconds())+1)
		if l.nowFunc != nil {
			base.RetryAfterSec = maxInt(1, int(st.cooldownUntil.Sub(now).Seconds())+1)
		}
		return base
	}

	// Layer 1: Burst guard (10s)
	if len(st.burstHits) >= l.policy.Burst10s {
		retry := maxInt(1, int(st.burstHits[0].Add(10*time.Second).Sub(now).Seconds())+1)
		l.recordStrike(st, now)
		base.Allowed = false
		base.Reason = "burst_limit_exceeded_max_10_requests_per_10s"
		base.RetryAfterSec = retry
		return base
	}

	// Layer 2: Per-minute sliding window
	if len(st.minuteHits) >= l.policy.PerMinute {
		retry := maxInt(1, int(resetMin.Sub(now).Seconds())+1)
		l.recordStrike(st, now)
		base.Allowed = false
		base.Reason = "minute_rate_limit_exceeded"
		base.RetryAfterSec = retry
		return base
	}

	// Layer 3: Daily fair-use quota
	if len(st.dayHits) >= l.policy.PerDay {
		retry := maxInt(1, int(resetDay.Sub(now).Seconds())+1)
		base.Allowed = false
		base.Reason = "daily_fair_use_quota_exceeded"
		base.RetryAfterSec = retry
		return base
	}

	// Record allowed hit
	st.burstHits = append(st.burstHits, now)
	st.minuteHits = append(st.minuteHits, now)
	st.dayHits = append(st.dayHits, now)

	base.Allowed = true
	base.RemainingMinute = maxInt(0, l.policy.PerMinute-len(st.minuteHits))
	base.RemainingDay = maxInt(0, l.policy.PerDay-len(st.dayHits))
	return base
}

func (l *Limiter) recordStrike(st *clientState, now time.Time) {
	st.strikes = append(st.strikes, now)
	if l.policy.StrikeThreshold > 0 && len(st.strikes) >= l.policy.StrikeThreshold {
		st.cooldownUntil = now.Add(l.policy.Cooldown)
		st.strikes = nil
	}
}

func (l *Limiter) cleanupLoop() {
	ticker := time.NewTicker(10 * time.Minute)
	defer ticker.Stop()
	for {
		select {
		case <-ticker.C:
			l.mu.Lock()
			cutoff := l.nowFunc().Add(-25 * time.Hour)
			for ip, st := range l.clients {
				if st.lastSeen.Before(cutoff) {
					delete(l.clients, ip)
				}
			}
			l.mu.Unlock()
		case <-l.stopCh:
			return
		}
	}
}

func pruneOlderThan(ts []time.Time, cutoff time.Time) []time.Time {
	idx := 0
	for idx < len(ts) && ts[idx].Before(cutoff) {
		idx++
	}
	if idx == 0 {
		return ts
	}
	remaining := make([]time.Time, len(ts)-idx)
	copy(remaining, ts[idx:])
	return remaining
}

func nextReset(ts []time.Time, window time.Duration, now time.Time) time.Time {
	if len(ts) == 0 {
		return now.Add(window)
	}
	return ts[0].Add(window)
}

func maxInt(a, b int) int {
	if a > b {
		return a
	}
	return b
}
