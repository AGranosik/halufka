// Package ratelimit counts failed attempts per endpoint and client IP in a
// fixed window. Once an address has reached the failure limit on an endpoint,
// further attempts on that endpoint are refused until the window ends.
//
// Only failures are counted. Attempts refused by Check are not counted, and
// successful attempts are never recorded.
package ratelimit

import (
	"context"
	"errors"
	"fmt"
	"net/netip"
	"time"
)

const (
	// maxFailures is the number of failed attempts allowed in one window.
	maxFailures = 5
	// window is the fixed length of a counting window. It starts at the first
	// failure of the window.
	window = 15 * time.Minute
)

// Endpoint names a rate-limited route. The values match the endpoint CHECK
// constraint in the rate_limit_counters table.
type Endpoint string

// Endpoints that are rate limited.
const (
	Login         Endpoint = "login"
	Register      Endpoint = "register"
	ResetCheck    Endpoint = "reset_check"
	ResetComplete Endpoint = "reset_complete"
)

// ErrInvalidIP is returned when the client address is the zero netip.Addr.
var ErrInvalidIP = errors.New("ratelimit: invalid client address")

// Clock supplies the current time. Tests substitute a fake one.
type Clock interface {
	Now() time.Time
}

// SystemClock reads the wall clock.
type SystemClock struct{}

// Now returns the current time.
func (SystemClock) Now() time.Time { return time.Now() }

// Counter is the failure count of one endpoint and client address. The zero
// value means no failures are recorded.
type Counter struct {
	WindowStart time.Time
	Failures    int
}

// Store persists failure counters. The limiter owns the decisions; the store
// owns the atomicity of each write.
type Store interface {
	// Get returns the counter for the endpoint and address. A missing counter
	// is returned as the zero Counter with a nil error.
	Get(ctx context.Context, endpoint Endpoint, ip netip.Addr) (Counter, error)

	// AddFailure atomically records one failure at now. If the counter's window
	// has ended (window start + window <= now), or there is no counter, a new
	// window starts at now with one failure. Otherwise the failure count goes up
	// by one. The read and the write must be one atomic step.
	AddFailure(ctx context.Context, endpoint Endpoint, ip netip.Addr, now time.Time, window time.Duration) error
}

// Limiter decides whether an attempt may proceed and counts failures.
type Limiter struct {
	store Store
	clock Clock
}

// New returns a Limiter that keeps its counters in store and reads time from clock.
func New(store Store, clock Clock) *Limiter {
	return &Limiter{store: store, clock: clock}
}

// Check reports whether an attempt from ip on endpoint may proceed. It does
// not change any counter. When the attempt is refused, retryAfter is the time
// until the window ends, rounded up to a whole second, and is at least one
// second. When it is allowed, retryAfter is zero.
func (l *Limiter) Check(ctx context.Context, endpoint Endpoint, ip netip.Addr) (allowed bool, retryAfter time.Duration, err error) {
	ip, err = normalize(ip)
	if err != nil {
		return false, 0, err
	}
	c, err := l.store.Get(ctx, endpoint, ip)
	if err != nil {
		return false, 0, fmt.Errorf("reading failures for %s: %w", endpoint, err)
	}
	now := l.clock.Now()
	end := c.WindowStart.Add(window)
	if c.Failures < maxFailures || !now.Before(end) {
		return true, 0, nil
	}
	return false, roundUpToSecond(end.Sub(now)), nil
}

// RecordFailure counts one failed attempt from ip on endpoint. Call it only
// for attempts that failed; refused and successful attempts are not counted.
func (l *Limiter) RecordFailure(ctx context.Context, endpoint Endpoint, ip netip.Addr) error {
	ip, err := normalize(ip)
	if err != nil {
		return err
	}
	err = l.store.AddFailure(ctx, endpoint, ip, l.clock.Now(), window)
	if err != nil {
		return fmt.Errorf("recording failure for %s: %w", endpoint, err)
	}
	return nil
}

// normalize rejects the zero address and maps IPv4-mapped IPv6 addresses to
// their IPv4 form, so one client has one counter.
func normalize(ip netip.Addr) (netip.Addr, error) {
	if !ip.IsValid() {
		return netip.Addr{}, ErrInvalidIP
	}
	return ip.Unmap(), nil
}

// roundUpToSecond rounds a positive duration up to a whole number of seconds.
func roundUpToSecond(d time.Duration) time.Duration {
	seconds := (d + time.Second - 1) / time.Second
	return seconds * time.Second
}
