// Package dbtest creates a throwaway database per integration test.
package dbtest

import (
	"context"
	"crypto/rand"
	"encoding/hex"
	"net/url"
	"os"
	"testing"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

const envName = "TEST_DATABASE_URL"

// NewURL creates a database named test_<random> on the server in
// TEST_DATABASE_URL and returns a URL for it. The database is dropped when
// the test ends. A missing variable fails the test; it never skips.
func NewURL(t testing.TB) string {
	t.Helper()
	admin := os.Getenv(envName)
	if admin == "" {
		t.Fatalf("%s is not set", envName)
	}
	u, err := url.Parse(admin)
	if err != nil {
		t.Fatalf("parsing %s: %v", envName, err)
	}
	var b [8]byte
	if _, err := rand.Read(b[:]); err != nil {
		t.Fatalf("random name: %v", err)
	}
	name := "test_" + hex.EncodeToString(b[:])
	ident := pgx.Identifier{name}.Sanitize()

	exec(t, admin, "CREATE DATABASE "+ident)
	t.Cleanup(func() { exec(t, admin, "DROP DATABASE IF EXISTS "+ident+" WITH (FORCE)") })

	u.Path = "/" + name
	return u.String()
}

// NewPool is NewURL plus a pool that is closed before the database is dropped.
func NewPool(t testing.TB, maxConns int32) *pgxpool.Pool {
	t.Helper()
	cfg, err := pgxpool.ParseConfig(NewURL(t))
	if err != nil {
		t.Fatalf("parsing test url: %v", err)
	}
	cfg.MaxConns = maxConns
	pool, err := pgxpool.NewWithConfig(context.Background(), cfg)
	if err != nil {
		t.Fatalf("creating test pool: %v", err)
	}
	t.Cleanup(pool.Close)
	return pool
}

func exec(t testing.TB, dsn, stmt string) {
	t.Helper()
	ctx, cancel := context.WithTimeout(context.Background(), 15*time.Second)
	defer cancel()
	conn, err := pgx.Connect(ctx, dsn)
	if err != nil {
		t.Fatalf("connecting to %s server: %v", envName, err)
	}
	defer func() { _ = conn.Close(ctx) }()
	if _, err := conn.Exec(ctx, stmt); err != nil {
		t.Fatalf("%s: %v", stmt, err)
	}
}
