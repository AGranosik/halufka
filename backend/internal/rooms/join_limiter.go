package rooms

import (
	"net/netip"
	"sync"
	"time"
)

const (
	// joinFailureLimit is the number of failed checks that one client address may make
	// in one window (REQ-R034).
	joinFailureLimit = 5
	// joinWindow is the fixed length of the window (REQ-R034).
	joinWindow = 15 * time.Minute
)

// MemoryJoinLimiter counts the failed invitation checks (route R10) of each client
// address in process memory (REQ-R034; ANSWER-R74). The counts are not in the
// database. A restart clears them, and two processes do not share them.
//
// The window rule is the one of the auth rate limit (REQ-R034, auth REQ-027): the
// window starts at the first failure, a window that has ended no longer counts, and
// an attempt is refused only while the count is at the limit and the window is open.
// Only RecordFailure counts. Check never does.
//
// Use NewMemoryJoinLimiter. The zero value has no map and must not be used. The
// limiter is safe for concurrent use.
type MemoryJoinLimiter struct {
	now func() time.Time

	mu      sync.Mutex
	counts  map[netip.Addr]joinCount
	sweptAt time.Time
}

// joinCount is the failure count of one client address in its window.
type joinCount struct {
	windowStart time.Time
	failures    int
}

// NewMemoryJoinLimiter returns a limiter that reads the time from now.
func NewMemoryJoinLimiter(now func() time.Time) *MemoryJoinLimiter {
	return &MemoryJoinLimiter{now: now, counts: make(map[netip.Addr]joinCount)}
}

// Check reports whether an attempt from ip may go on. When it may not, retryAfter is
// the time until the window ends. Check changes no count.
func (l *MemoryJoinLimiter) Check(ip netip.Addr) (allowed bool, retryAfter time.Duration) {
	ip = ip.Unmap()
	l.mu.Lock()
	defer l.mu.Unlock()
	now := l.now()
	c, ok := l.counts[ip]
	if !ok {
		return true, 0
	}
	end := c.windowStart.Add(joinWindow)
	if c.failures < joinFailureLimit || !now.Before(end) {
		return true, 0
	}
	return false, end.Sub(now)
}

// RecordFailure counts one failed attempt from ip. Call it only for an attempt that
// failed: a refused attempt and a successful one are not counted (REQ-R034).
func (l *MemoryJoinLimiter) RecordFailure(ip netip.Addr) {
	ip = ip.Unmap()
	l.mu.Lock()
	defer l.mu.Unlock()
	now := l.now()
	l.sweep(now)
	c, ok := l.counts[ip]
	if !ok || !now.Before(c.windowStart.Add(joinWindow)) {
		l.counts[ip] = joinCount{windowStart: now, failures: 1}
		return
	}
	c.failures++
	l.counts[ip] = c
}

// sweep drops the counts whose window has ended. It runs at most once per window, so
// the map does not grow without bound and the cost is not paid on every failure.
// The caller holds l.mu.
func (l *MemoryJoinLimiter) sweep(now time.Time) {
	if now.Sub(l.sweptAt) < joinWindow {
		return
	}
	l.sweptAt = now
	for ip, c := range l.counts {
		if !now.Before(c.windowStart.Add(joinWindow)) {
			delete(l.counts, ip)
		}
	}
}
