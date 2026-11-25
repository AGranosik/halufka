package ratelimit

import (
	"context"
	"errors"
	"fmt"
	"net/netip"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

// PostgresStore keeps failure counters in the rate_limit_counters table, so
// every API replica shares them.
type PostgresStore struct {
	pool *pgxpool.Pool
}

var _ Store = (*PostgresStore)(nil)

// NewPostgresStore returns a store that uses pool.
func NewPostgresStore(pool *pgxpool.Pool) *PostgresStore {
	return &PostgresStore{pool: pool}
}

const getCounterSQL = `
SELECT window_start, failures
FROM rate_limit_counters
WHERE endpoint = $1 AND client_ip = $2::inet`

// addFailureSQL creates the row for a first failure, or updates it in one
// statement. The row lock taken by ON CONFLICT makes concurrent failures
// serialize, so each one is counted once. When the stored window has ended
// (window_start + window <= now), the window restarts at now with one failure.
const addFailureSQL = `
INSERT INTO rate_limit_counters AS c (endpoint, client_ip, window_start, failures)
VALUES ($1, $2::inet, $3::timestamptz, 1)
ON CONFLICT (endpoint, client_ip) DO UPDATE SET
    window_start = CASE
        WHEN c.window_start + $4::integer * interval '1 second' <= EXCLUDED.window_start
        THEN EXCLUDED.window_start
        ELSE c.window_start
    END,
    failures = CASE
        WHEN c.window_start + $4::integer * interval '1 second' <= EXCLUDED.window_start
        THEN 1
        ELSE c.failures + 1
    END`

// Get returns the counter for the endpoint and address. A missing row is the
// zero Counter with a nil error.
func (s *PostgresStore) Get(ctx context.Context, endpoint Endpoint, ip netip.Addr) (Counter, error) {
	var c Counter
	err := s.pool.QueryRow(ctx, getCounterSQL, string(endpoint), ip.String()).
		Scan(&c.WindowStart, &c.Failures)
	if errors.Is(err, pgx.ErrNoRows) {
		return Counter{}, nil
	}
	if err != nil {
		return Counter{}, fmt.Errorf("reading failure counter: %w", err)
	}
	return c, nil
}

// AddFailure atomically records one failure at now. The window length is
// passed in whole seconds, which the SQL turns into an interval.
func (s *PostgresStore) AddFailure(ctx context.Context, endpoint Endpoint, ip netip.Addr, now time.Time, window time.Duration) error {
	_, err := s.pool.Exec(ctx, addFailureSQL,
		string(endpoint), ip.String(), now, int(window/time.Second))
	if err != nil {
		return fmt.Errorf("upserting failure counter: %w", err)
	}
	return nil
}
