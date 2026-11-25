package ratelimit_test

import (
	"context"
	"errors"
	"net/netip"
	"testing"
	"time"

	"github.com/AGranosik/halufka/backend/internal/ratelimit"
)

const (
	testWindow = 15 * time.Minute
	testLimit  = 5
)

// Compile-time check that the fake satisfies the consumer-side interface.
var _ ratelimit.Store = (*fakeStore)(nil)

var errBoom = errors.New("store unavailable")

type fakeClock struct{ now time.Time }

func (c *fakeClock) Now() time.Time { return c.now }

func (c *fakeClock) Advance(d time.Duration) { c.now = c.now.Add(d) }

type storeKey struct {
	endpoint ratelimit.Endpoint
	ip       netip.Addr
}

// fakeStore keeps counters in memory. Its window rule mirrors the SQL upsert:
// a row whose window has ended starts a new window at the next failure.
type fakeStore struct {
	rows     map[storeKey]ratelimit.Counter
	err      error
	addCalls int
}

func newFakeStore() *fakeStore {
	return &fakeStore{rows: make(map[storeKey]ratelimit.Counter)}
}

func (s *fakeStore) Get(_ context.Context, ep ratelimit.Endpoint, ip netip.Addr) (ratelimit.Counter, error) {
	if s.err != nil {
		return ratelimit.Counter{}, s.err
	}
	return s.rows[storeKey{ep, ip}], nil
}

func (s *fakeStore) AddFailure(_ context.Context, ep ratelimit.Endpoint, ip netip.Addr, now time.Time, window time.Duration) error {
	s.addCalls++
	if s.err != nil {
		return s.err
	}
	k := storeKey{ep, ip}
	c := s.rows[k]
	if c.Failures == 0 || !now.Before(c.WindowStart.Add(window)) {
		c = ratelimit.Counter{WindowStart: now}
	}
	c.Failures++
	s.rows[k] = c
	return nil
}

type fixture struct {
	clock *fakeClock
	store *fakeStore
	lim   *ratelimit.Limiter
}

func newFixture() *fixture {
	clock := &fakeClock{now: time.Date(2026, 11, 25, 12, 0, 0, 0, time.UTC)}
	store := newFakeStore()
	return &fixture{clock: clock, store: store, lim: ratelimit.New(store, clock)}
}

func addr(s string) netip.Addr { return netip.MustParseAddr(s) }

func recordN(t *testing.T, lim *ratelimit.Limiter, ep ratelimit.Endpoint, ip netip.Addr, n int) {
	t.Helper()
	for i := range n {
		if err := lim.RecordFailure(context.Background(), ep, ip); err != nil {
			t.Fatalf("RecordFailure %d: %v", i+1, err)
		}
	}
}

func mustCheck(t *testing.T, lim *ratelimit.Limiter, ep ratelimit.Endpoint, ip netip.Addr) (bool, time.Duration) {
	t.Helper()
	allowed, retryAfter, err := lim.Check(context.Background(), ep, ip)
	if err != nil {
		t.Fatalf("Check: %v", err)
	}
	return allowed, retryAfter
}

func TestFailuresBelowLimitAreAllowed(t *testing.T) {
	t.Parallel()
	f := newFixture()
	recordN(t, f.lim, ratelimit.Login, addr("203.0.113.10"), testLimit-1)

	allowed, retryAfter := mustCheck(t, f.lim, ratelimit.Login, addr("203.0.113.10"))
	if !allowed || retryAfter != 0 {
		t.Fatalf("after 4 failures: allowed=%t retryAfter=%v, want allowed with no retry", allowed, retryAfter)
	}
}

func TestFifthFailureRefusesNextCheck(t *testing.T) {
	t.Parallel()
	f := newFixture()
	ip := addr("203.0.113.10")
	recordN(t, f.lim, ratelimit.Login, ip, testLimit)

	allowed, retryAfter := mustCheck(t, f.lim, ratelimit.Login, ip)
	if allowed {
		t.Fatal("after 5 failures: allowed, want refused")
	}
	if retryAfter != testWindow {
		t.Fatalf("retryAfter = %v, want %v", retryAfter, testWindow)
	}
}

func TestRefusedCheckDoesNotIncrement(t *testing.T) {
	t.Parallel()
	f := newFixture()
	ip := addr("203.0.113.10")
	recordN(t, f.lim, ratelimit.Login, ip, testLimit)
	before := f.store.addCalls

	for range 3 {
		if allowed, _ := mustCheck(t, f.lim, ratelimit.Login, ip); allowed {
			t.Fatal("refused check was allowed")
		}
	}
	if f.store.addCalls != before {
		t.Fatalf("Check recorded %d failures, want none", f.store.addCalls-before)
	}
}

func TestSuccessDoesNotCount(t *testing.T) {
	t.Parallel()
	f := newFixture()
	ip := addr("203.0.113.10")

	// Successful attempts never call RecordFailure. Twenty of them must not
	// use up the limit, so four failures afterwards are still allowed.
	for range 20 {
		if allowed, _ := mustCheck(t, f.lim, ratelimit.Login, ip); !allowed {
			t.Fatal("check refused without any failure")
		}
	}
	recordN(t, f.lim, ratelimit.Login, ip, testLimit-1)

	if allowed, _ := mustCheck(t, f.lim, ratelimit.Login, ip); !allowed {
		t.Fatal("after 4 failures and 20 successes: refused, want allowed")
	}
}

func TestWindowStartsAtFirstFailure(t *testing.T) {
	t.Parallel()
	f := newFixture()
	ip := addr("203.0.113.10")
	recordN(t, f.lim, ratelimit.Login, ip, 1)

	f.clock.Advance(10 * time.Minute)
	recordN(t, f.lim, ratelimit.Login, ip, testLimit-1)

	allowed, retryAfter := mustCheck(t, f.lim, ratelimit.Login, ip)
	if allowed || retryAfter != 5*time.Minute {
		t.Fatalf("at +10m: allowed=%t retryAfter=%v, want refused with 5m (window fixed at first failure)", allowed, retryAfter)
	}

	f.clock.Advance(5 * time.Minute)
	if allowed, _ := mustCheck(t, f.lim, ratelimit.Login, ip); !allowed {
		t.Fatal("at +15m: refused, want allowed when the window has ended")
	}
}

func TestWindowEndResetsCount(t *testing.T) {
	t.Parallel()
	f := newFixture()
	ip := addr("203.0.113.10")
	recordN(t, f.lim, ratelimit.Login, ip, testLimit)

	f.clock.Advance(testWindow)
	if allowed, retryAfter := mustCheck(t, f.lim, ratelimit.Login, ip); !allowed || retryAfter != 0 {
		t.Fatalf("at window end: allowed=%t retryAfter=%v, want allowed", allowed, retryAfter)
	}

	recordN(t, f.lim, ratelimit.Login, ip, testLimit-1)
	if allowed, _ := mustCheck(t, f.lim, ratelimit.Login, ip); !allowed {
		t.Fatal("new window with 4 failures: refused, want allowed")
	}

	recordN(t, f.lim, ratelimit.Login, ip, 1)
	allowed, retryAfter := mustCheck(t, f.lim, ratelimit.Login, ip)
	if allowed || retryAfter != testWindow {
		t.Fatalf("new window with 5 failures: allowed=%t retryAfter=%v, want refused with %v", allowed, retryAfter, testWindow)
	}
}

func TestRetryAfterIsCeilingOfRemainingSeconds(t *testing.T) {
	t.Parallel()
	tests := []struct {
		name        string
		elapsed     time.Duration
		wantAllowed bool
		wantRetry   time.Duration
	}{
		{name: "at first failure", elapsed: 0, wantRetry: 15 * time.Minute},
		{name: "one nanosecond later rounds up to whole window", elapsed: time.Nanosecond, wantRetry: 15 * time.Minute},
		{name: "one second later", elapsed: time.Second, wantRetry: 14*time.Minute + 59*time.Second},
		{name: "half a second left rounds up to one second", elapsed: 14*time.Minute + 59*time.Second + 500*time.Millisecond, wantRetry: time.Second},
		{name: "one nanosecond left rounds up to one second", elapsed: testWindow - time.Nanosecond, wantRetry: time.Second},
		{name: "window end is allowed", elapsed: testWindow, wantAllowed: true},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			f := newFixture()
			ip := addr("203.0.113.10")
			recordN(t, f.lim, ratelimit.Login, ip, testLimit)
			f.clock.Advance(tt.elapsed)

			allowed, retryAfter := mustCheck(t, f.lim, ratelimit.Login, ip)
			if allowed != tt.wantAllowed {
				t.Fatalf("allowed = %t, want %t", allowed, tt.wantAllowed)
			}
			if retryAfter != tt.wantRetry {
				t.Fatalf("retryAfter = %v, want %v", retryAfter, tt.wantRetry)
			}
			if !allowed && retryAfter <= 0 {
				t.Fatalf("refused with non-positive retryAfter %v", retryAfter)
			}
		})
	}
}

func TestKeysAreSeparatedByIPAndEndpoint(t *testing.T) {
	t.Parallel()
	tests := []struct {
		name        string
		endpoint    ratelimit.Endpoint
		ip          string
		wantAllowed bool
	}{
		{name: "same endpoint, same IP is refused", endpoint: ratelimit.Login, ip: "203.0.113.10", wantAllowed: false},
		{name: "same endpoint, other IPv4 is allowed", endpoint: ratelimit.Login, ip: "203.0.113.11", wantAllowed: true},
		{name: "same endpoint, IPv6 is allowed", endpoint: ratelimit.Login, ip: "2001:db8::10", wantAllowed: true},
		{name: "same IPv4 in mapped IPv6 form is refused", endpoint: ratelimit.Login, ip: "::ffff:203.0.113.10", wantAllowed: false},
		{name: "register from same IP is allowed", endpoint: ratelimit.Register, ip: "203.0.113.10", wantAllowed: true},
		{name: "reset check from same IP is allowed", endpoint: ratelimit.ResetCheck, ip: "203.0.113.10", wantAllowed: true},
		{name: "reset complete from same IP is allowed", endpoint: ratelimit.ResetComplete, ip: "203.0.113.10", wantAllowed: true},
	}

	f := newFixture()
	recordN(t, f.lim, ratelimit.Login, addr("203.0.113.10"), testLimit)
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			allowed, _ := mustCheck(t, f.lim, tt.endpoint, addr(tt.ip))
			if allowed != tt.wantAllowed {
				t.Fatalf("allowed = %t, want %t", allowed, tt.wantAllowed)
			}
		})
	}
}

func TestStoreErrorsAreReturned(t *testing.T) {
	t.Parallel()
	f := newFixture()
	f.store.err = errBoom
	ip := addr("203.0.113.10")

	allowed, _, err := f.lim.Check(context.Background(), ratelimit.Login, ip)
	if !errors.Is(err, errBoom) {
		t.Fatalf("Check error = %v, want wrapped %v", err, errBoom)
	}
	if allowed {
		t.Fatal("Check allowed on store error; a store failure must not let the attempt through silently")
	}

	err = f.lim.RecordFailure(context.Background(), ratelimit.Login, ip)
	if !errors.Is(err, errBoom) {
		t.Fatalf("RecordFailure error = %v, want wrapped %v", err, errBoom)
	}
}

func TestInvalidIPIsRejected(t *testing.T) {
	t.Parallel()
	f := newFixture()
	var zero netip.Addr

	_, _, err := f.lim.Check(context.Background(), ratelimit.Login, zero)
	if !errors.Is(err, ratelimit.ErrInvalidIP) {
		t.Fatalf("Check error = %v, want ErrInvalidIP", err)
	}
	err = f.lim.RecordFailure(context.Background(), ratelimit.Login, zero)
	if !errors.Is(err, ratelimit.ErrInvalidIP) {
		t.Fatalf("RecordFailure error = %v, want ErrInvalidIP", err)
	}
	if f.store.addCalls != 0 {
		t.Fatalf("store written for invalid IP: %d calls", f.store.addCalls)
	}
}
