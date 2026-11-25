package session_test

import (
	"context"
	"errors"
	"log/slog"
	"sync"
	"testing"
	"time"

	"github.com/AGranosik/halufka/backend/internal/session"
)

// waitTimeout bounds every wait on the sweeper so a broken test fails instead of hanging.
const waitTimeout = 5 * time.Second

// fakeExpirer counts its calls and returns the configured errors in order.
type fakeExpirer struct {
	mu     sync.Mutex
	calls  int
	errs   []error
	signal chan struct{}
}

func newFakeExpirer(errs ...error) *fakeExpirer {
	return &fakeExpirer{errs: errs, signal: make(chan struct{}, 64)}
}

func (f *fakeExpirer) DeleteExpired(_ context.Context) (int64, error) {
	f.mu.Lock()
	f.calls++
	var err error
	if f.calls <= len(f.errs) {
		err = f.errs[f.calls-1]
	}
	f.mu.Unlock()
	select {
	case f.signal <- struct{}{}:
	default:
	}
	return 0, err
}

// startSweeper runs the sweeper in its own goroutine and returns a channel
// that closes when Run returns.
func startSweeper(ctx context.Context, e session.Expirer, interval time.Duration) <-chan struct{} {
	done := make(chan struct{})
	s := session.NewSweeper(e, interval, slog.New(slog.DiscardHandler))
	go func() {
		defer close(done)
		s.Run(ctx)
	}()
	return done
}

// waitCalls waits for n sweeps to start.
func waitCalls(t *testing.T, f *fakeExpirer, n int) {
	t.Helper()
	timeout := time.After(waitTimeout)
	for got := 0; got < n; {
		select {
		case <-f.signal:
			got++
		case <-timeout:
			t.Fatalf("only saw sweeps before the timeout, want %d", n)
		}
	}
}

func TestSweeperRunsAtStartAndEachInterval(t *testing.T) {
	t.Parallel()
	f := newFakeExpirer()
	ctx, cancel := context.WithCancel(t.Context())
	done := startSweeper(ctx, f, time.Millisecond)

	waitCalls(t, f, 3)
	cancel()
	waitDone(t, done)
}

func TestSweeperKeepsRunningAfterAFailedSweep(t *testing.T) {
	t.Parallel()
	f := newFakeExpirer(errors.New("connection reset"))
	ctx, cancel := context.WithCancel(t.Context())
	done := startSweeper(ctx, f, time.Millisecond)

	waitCalls(t, f, 3)
	cancel()
	waitDone(t, done)
}

func TestSweeperStopsWhenCancelled(t *testing.T) {
	t.Parallel()
	f := newFakeExpirer()
	ctx, cancel := context.WithCancel(t.Context())
	// An hour between sweeps: the only way out of the wait is cancellation.
	done := startSweeper(ctx, f, time.Hour)

	waitCalls(t, f, 1)
	cancel()
	waitDone(t, done)
}

func waitDone(t *testing.T, done <-chan struct{}) {
	t.Helper()
	select {
	case <-done:
	case <-time.After(waitTimeout):
		t.Fatal("sweeper did not stop after cancellation")
	}
}
