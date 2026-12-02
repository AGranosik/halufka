package rooms_test

import (
	"net/netip"
	"sync"
	"testing"
	"time"

	"github.com/AGranosik/halufka/backend/internal/rooms"
)

// testAddrA and testAddrB are two client addresses of the limiter tests.
var (
	testAddrA = netip.MustParseAddr("192.0.2.10")
	testAddrB = netip.MustParseAddr("192.0.2.11")
)

// limiterAt returns a limiter whose clock is set to at, and a function that moves the clock.
func limiterAt(at time.Time) (*rooms.MemoryJoinLimiter, *fakeClock) {
	clock := &fakeClock{now: at}
	return rooms.NewMemoryJoinLimiter(clock.Now), clock
}

// recordFailures records n failed attempts from ip.
func recordFailures(l *rooms.MemoryJoinLimiter, ip netip.Addr, n int) {
	for range n {
		l.RecordFailure(ip)
	}
}

func TestMemoryJoinLimiter(t *testing.T) {
	t.Parallel()
	t.Run("allows attempts until five failures are recorded, then refuses (REQ-R034)", func(t *testing.T) {
		t.Parallel()
		l, _ := limiterAt(testNow)
		recordFailures(l, testAddrA, 4)
		if allowed, _ := l.Check(testAddrA); !allowed {
			t.Fatal("refused after 4 failures, want allowed")
		}
		l.RecordFailure(testAddrA)
		if allowed, _ := l.Check(testAddrA); allowed {
			t.Fatal("allowed after 5 failures, want refused")
		}
	})
	t.Run("a fresh address is allowed (REQ-R034)", func(t *testing.T) {
		t.Parallel()
		l, _ := limiterAt(testNow)
		if allowed, retry := l.Check(testAddrA); !allowed || retry != 0 {
			t.Fatalf("Check = %v, %v; want allowed with no wait", allowed, retry)
		}
	})
	t.Run("the refusal says how long until the window ends (REQ-R034)", func(t *testing.T) {
		t.Parallel()
		l, clock := limiterAt(testNow)
		recordFailures(l, testAddrA, 5)
		clock.now = testNow.Add(5 * time.Minute)
		allowed, retry := l.Check(testAddrA)
		if allowed {
			t.Fatal("allowed inside the window, want refused")
		}
		if want := 10 * time.Minute; retry != want {
			t.Fatalf("retryAfter = %v, want %v", retry, want)
		}
	})
	t.Run("refusals do not move the window end (fixed window)", func(t *testing.T) {
		t.Parallel()
		l, clock := limiterAt(testNow)
		recordFailures(l, testAddrA, 5)
		clock.now = testNow.Add(10 * time.Minute)
		for range 20 {
			l.Check(testAddrA)
		}
		_, retry := l.Check(testAddrA)
		if want := 5 * time.Minute; retry != want {
			t.Fatalf("retryAfter after refusals = %v, want %v", retry, want)
		}
	})
	t.Run("allowed again exactly when the 15-minute window ends (REQ-R034)", func(t *testing.T) {
		t.Parallel()
		l, clock := limiterAt(testNow)
		recordFailures(l, testAddrA, 5)
		clock.now = testNow.Add(15*time.Minute - time.Nanosecond)
		if allowed, _ := l.Check(testAddrA); allowed {
			t.Fatal("allowed one nanosecond before the window ends, want refused")
		}
		clock.now = testNow.Add(15 * time.Minute)
		if allowed, retry := l.Check(testAddrA); !allowed || retry != 0 {
			t.Fatalf("Check at the window end = %v, %v; want allowed", allowed, retry)
		}
	})
	t.Run("the window starts at the first failure, not at the first check", func(t *testing.T) {
		t.Parallel()
		l, clock := limiterAt(testNow)
		l.RecordFailure(testAddrA)
		clock.now = testNow.Add(10 * time.Minute)
		recordFailures(l, testAddrA, 4)
		clock.now = testNow.Add(14 * time.Minute)
		if allowed, _ := l.Check(testAddrA); allowed {
			t.Fatal("allowed at minute 14 of a window that started at minute 0, want refused")
		}
		clock.now = testNow.Add(15 * time.Minute)
		if allowed, _ := l.Check(testAddrA); !allowed {
			t.Fatal("refused at minute 15, want allowed")
		}
	})
	t.Run("a failure after the window ended starts a new window", func(t *testing.T) {
		t.Parallel()
		l, clock := limiterAt(testNow)
		recordFailures(l, testAddrA, 5)
		clock.now = testNow.Add(20 * time.Minute)
		l.RecordFailure(testAddrA)
		recordFailures(l, testAddrA, 3)
		if allowed, _ := l.Check(testAddrA); !allowed {
			t.Fatal("refused with 4 failures in the new window, want allowed")
		}
		l.RecordFailure(testAddrA)
		if allowed, _ := l.Check(testAddrA); allowed {
			t.Fatal("allowed with 5 failures in the new window, want refused")
		}
	})
	t.Run("the counts are kept per client address", func(t *testing.T) {
		t.Parallel()
		l, _ := limiterAt(testNow)
		recordFailures(l, testAddrA, 5)
		if allowed, _ := l.Check(testAddrB); !allowed {
			t.Fatal("address B refused because of the failures of address A")
		}
	})
	t.Run("an IPv4-mapped IPv6 address counts as its IPv4 form", func(t *testing.T) {
		t.Parallel()
		l, _ := limiterAt(testNow)
		mapped := netip.MustParseAddr("::ffff:192.0.2.10")
		recordFailures(l, mapped, 5)
		if allowed, _ := l.Check(testAddrA); allowed {
			t.Fatal("allowed the IPv4 form after 5 failures of the mapped form, want refused")
		}
	})
	t.Run("concurrent failures are all counted", func(t *testing.T) {
		t.Parallel()
		l, _ := limiterAt(testNow)
		var wg sync.WaitGroup
		for range 50 {
			wg.Add(1)
			go func() {
				defer wg.Done()
				l.RecordFailure(testAddrA)
			}()
		}
		wg.Wait()
		if allowed, _ := l.Check(testAddrA); allowed {
			t.Fatal("allowed after 50 concurrent failures, want refused")
		}
	})
}
