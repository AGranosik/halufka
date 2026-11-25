//go:build integration

package ratelimit_test

import (
	"context"
	"errors"
	"sync"
	"testing"
	"time"

	"github.com/jackc/pgx/v5/pgconn"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/AGranosik/halufka/backend/internal/db"
	"github.com/AGranosik/halufka/backend/internal/ratelimit"
	"github.com/AGranosik/halufka/backend/internal/testutil/dbtest"
)

// sqlCheckViolation is the SQLSTATE for a refused CHECK constraint.
const sqlCheckViolation = "23514"

// concurrentFailures is the number of simultaneous failures in the race tests.
const concurrentFailures = 50

// migratedPool returns a pool on a fresh database with every migration applied.
func migratedPool(ctx context.Context, t *testing.T) *pgxpool.Pool {
	t.Helper()
	pool := dbtest.NewPool(t, concurrentFailures)
	m, err := db.NewMigrator(pool)
	if err != nil {
		t.Fatalf("NewMigrator: %v", err)
	}
	defer func() { _ = m.Close() }()
	if _, err := m.Up(ctx); err != nil {
		t.Fatalf("Up: %v", err)
	}
	return pool
}

// pgClock is a settable clock for the integration tests.
type pgClock struct{ now time.Time }

func (c *pgClock) Now() time.Time { return c.now }

// fireConcurrently runs n calls of fn at once and fails the test on any error.
func fireConcurrently(t *testing.T, n int, fn func() error) {
	t.Helper()
	var wg sync.WaitGroup
	errs := make(chan error, n)
	for range n {
		wg.Go(func() {
			errs <- fn()
		})
	}
	wg.Wait()
	close(errs)
	for err := range errs {
		if err != nil {
			t.Errorf("concurrent call: %v", err)
		}
	}
}

func requireCheckViolation(t *testing.T, err error) {
	t.Helper()
	var pgErr *pgconn.PgError
	if !errors.As(err, &pgErr) || pgErr.Code != sqlCheckViolation {
		t.Fatalf("error = %v, want SQLSTATE %s", err, sqlCheckViolation)
	}
}

func TestConcurrentFailuresCountExactly(t *testing.T) {
	t.Parallel()
	ctx := context.Background()
	store := ratelimit.NewPostgresStore(migratedPool(ctx, t))
	ip := addr("203.0.113.10")
	now := time.Date(2026, 11, 25, 12, 0, 0, 0, time.UTC)

	fireConcurrently(t, concurrentFailures, func() error {
		return store.AddFailure(ctx, ratelimit.Login, ip, now, testWindow)
	})

	got, err := store.Get(ctx, ratelimit.Login, ip)
	if err != nil {
		t.Fatalf("Get: %v", err)
	}
	if got.Failures != concurrentFailures {
		t.Fatalf("failures = %d, want exactly %d", got.Failures, concurrentFailures)
	}
	if !got.WindowStart.Equal(now) {
		t.Fatalf("window start = %v, want %v", got.WindowStart, now)
	}
}

// TestConcurrentFailuresAfterWindowEndCountExactly checks that the window reset
// happens once. If two concurrent failures both reset the window, the count
// would be one short.
func TestConcurrentFailuresAfterWindowEndCountExactly(t *testing.T) {
	t.Parallel()
	ctx := context.Background()
	store := ratelimit.NewPostgresStore(migratedPool(ctx, t))
	ip := addr("203.0.113.10")
	old := time.Date(2026, 11, 25, 10, 0, 0, 0, time.UTC)
	now := old.Add(2 * testWindow)

	for range testLimit {
		if err := store.AddFailure(ctx, ratelimit.Login, ip, old, testWindow); err != nil {
			t.Fatalf("seed AddFailure: %v", err)
		}
	}

	fireConcurrently(t, concurrentFailures, func() error {
		return store.AddFailure(ctx, ratelimit.Login, ip, now, testWindow)
	})

	got, err := store.Get(ctx, ratelimit.Login, ip)
	if err != nil {
		t.Fatalf("Get: %v", err)
	}
	if got.Failures != concurrentFailures {
		t.Fatalf("failures = %d, want exactly %d", got.Failures, concurrentFailures)
	}
	if !got.WindowStart.Equal(now) {
		t.Fatalf("window start = %v, want %v", got.WindowStart, now)
	}
}

func TestGetMissingCounterIsZero(t *testing.T) {
	t.Parallel()
	ctx := context.Background()
	store := ratelimit.NewPostgresStore(migratedPool(ctx, t))

	got, err := store.Get(ctx, ratelimit.Register, addr("203.0.113.10"))
	if err != nil {
		t.Fatalf("Get: %v", err)
	}
	if got != (ratelimit.Counter{}) {
		t.Fatalf("Get = %+v, want zero Counter", got)
	}
}

func TestLimiterOverPostgresRefusesAfterFifthFailure(t *testing.T) {
	t.Parallel()
	ctx := context.Background()
	clock := &pgClock{now: time.Date(2026, 11, 25, 12, 0, 0, 0, time.UTC)}
	lim := ratelimit.New(ratelimit.NewPostgresStore(migratedPool(ctx, t)), clock)
	ip := addr("203.0.113.10")

	for range testLimit {
		if err := lim.RecordFailure(ctx, ratelimit.Login, ip); err != nil {
			t.Fatalf("RecordFailure: %v", err)
		}
	}
	allowed, retryAfter, err := lim.Check(ctx, ratelimit.Login, ip)
	if err != nil {
		t.Fatalf("Check: %v", err)
	}
	if allowed || retryAfter != testWindow {
		t.Fatalf("after 5 failures: allowed=%t retryAfter=%v, want refused with %v", allowed, retryAfter, testWindow)
	}

	clock.now = clock.now.Add(testWindow)
	allowed, _, err = lim.Check(ctx, ratelimit.Login, ip)
	if err != nil {
		t.Fatalf("Check at window end: %v", err)
	}
	if !allowed {
		t.Fatal("at window end: refused, want allowed")
	}
}

func TestEndpointConstraintHolds(t *testing.T) {
	t.Parallel()
	ctx := context.Background()
	pool := migratedPool(ctx, t)
	store := ratelimit.NewPostgresStore(pool)
	ip := addr("203.0.113.10")
	now := time.Date(2026, 11, 25, 12, 0, 0, 0, time.UTC)

	valid := []ratelimit.Endpoint{ratelimit.Login, ratelimit.Register, ratelimit.ResetCheck, ratelimit.ResetComplete}
	for _, ep := range valid {
		t.Run("accepts "+string(ep), func(t *testing.T) {
			if err := store.AddFailure(ctx, ep, ip, now, testWindow); err != nil {
				t.Fatalf("AddFailure: %v", err)
			}
		})
	}

	t.Run("store refuses unknown endpoint", func(t *testing.T) {
		requireCheckViolation(t, store.AddFailure(ctx, "logout", ip, now, testWindow))
	})

	t.Run("table refuses unknown endpoint on direct insert", func(t *testing.T) {
		_, err := pool.Exec(ctx,
			`INSERT INTO rate_limit_counters (endpoint, client_ip, window_start, failures) VALUES ($1, $2::inet, $3, 1)`,
			"logout", ip.String(), now)
		requireCheckViolation(t, err)
	})
}
