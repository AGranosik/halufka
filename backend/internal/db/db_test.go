package db

import (
	"context"
	"io/fs"
	"slices"
	"strings"
	"testing"
	"time"
)

const secret = "s3cr3t-sentinel"

// closedPortURL is a DSN for a port nothing listens on, built from parts so
// no credential literal appears in the source.
func closedPortURL() string {
	return "postgres://halufka:" + secret + "@127.0.0.1:1/halufka?sslmode=disable"
}

func TestEmbeddedBaseline(t *testing.T) {
	t.Parallel()
	entries, err := fs.ReadDir(embeddedFS, "migrations")
	if err != nil {
		t.Fatalf("ReadDir: %v", err)
	}
	names := make([]string, 0, len(entries))
	for _, e := range entries {
		names = append(names, e.Name())
	}
	if !slices.Equal(names, expectedMigrations) {
		t.Fatalf("embedded migrations = %v, want %v", names, expectedMigrations)
	}

	raw, err := fs.ReadFile(embeddedFS, "migrations/0001_baseline.sql")
	if err != nil {
		t.Fatalf("ReadFile: %v", err)
	}
	text := string(raw)
	if strings.Contains(text, "\r") || strings.Contains(text, "\t") {
		t.Error("baseline contains CR or tab")
	}
	if n := strings.Count(text, "+goose"); n != 1 {
		t.Errorf("+goose occurs %d times, want 1", n)
	}
	lines := strings.Split(strings.TrimSpace(text), "\n")
	if lines[0] != "-- +goose Up" {
		t.Errorf("first line = %q", lines[0])
	}
	for _, l := range lines {
		if !strings.HasPrefix(l, "--") {
			t.Errorf("non-comment line %q", l)
		}
	}
	upper := strings.ToUpper(text)
	for _, kw := range []string{"CREATE", "ALTER", "DROP", "INSERT", "GOOSE DOWN"} {
		if strings.Contains(upper, kw) {
			t.Errorf("baseline contains %s", kw)
		}
	}
}

func TestNewPoolIsLazyAndConfigured(t *testing.T) {
	t.Parallel()
	pool, err := NewPool(context.Background(), PoolConfig{URL: closedPortURL(), MaxConns: 4, MinConns: 1})
	if err != nil {
		t.Fatalf("NewPool must not connect: %v", err)
	}
	defer pool.Close()

	cfg := pool.Config()
	if cfg.ConnConfig.ConnectTimeout != 3*time.Second {
		t.Errorf("ConnectTimeout = %v", cfg.ConnConfig.ConnectTimeout)
	}
	if cfg.MaxConnIdleTime != 2*time.Minute {
		t.Errorf("MaxConnIdleTime = %v", cfg.MaxConnIdleTime)
	}
	if cfg.MaxConnLifetime != 30*time.Minute {
		t.Errorf("MaxConnLifetime = %v", cfg.MaxConnLifetime)
	}
	if cfg.MaxConns != 4 || cfg.MinConns != 1 {
		t.Errorf("conns = %d/%d", cfg.MaxConns, cfg.MinConns)
	}
}

func TestNewPoolRejectsGarbageWithoutLeakingSecret(t *testing.T) {
	t.Parallel()
	for _, url := range []string{
		"postgres://halufka:" + secret + "@127.0.0.1:notaport/halufka",
		"postgres://halufka:" + secret + "@127.0.0.1:1/halufka?sslmode=bogus",
	} {
		_, err := NewPool(context.Background(), PoolConfig{URL: url, MaxConns: 2})
		if err == nil {
			t.Fatalf("expected an error for %q", url)
		}
		if strings.Contains(err.Error(), secret) {
			t.Errorf("error leaks the password: %v", err)
		}
	}
}

func TestMigratorListsBaseline(t *testing.T) {
	t.Parallel()
	pool, err := NewPool(context.Background(), PoolConfig{URL: closedPortURL(), MaxConns: 2})
	if err != nil {
		t.Fatalf("NewPool: %v", err)
	}
	defer pool.Close()

	m, err := NewMigrator(pool)
	if err != nil {
		t.Fatalf("NewMigrator must not connect: %v", err)
	}
	sources := m.provider.ListSources()
	got := make([]string, 0, len(sources))
	for _, s := range sources {
		got = append(got, s.Path)
	}
	if !slices.Equal(got, expectedMigrations) {
		t.Fatalf("sources = %v, want %v", got, expectedMigrations)
	}
	if err := m.Close(); err != nil {
		t.Fatalf("Close: %v", err)
	}
}

func TestMigratorFailsWithoutDatabase(t *testing.T) {
	t.Parallel()
	pool, err := NewPool(context.Background(), PoolConfig{URL: closedPortURL(), MaxConns: 2})
	if err != nil {
		t.Fatalf("NewPool: %v", err)
	}
	defer pool.Close()
	m, err := NewMigrator(pool)
	if err != nil {
		t.Fatalf("NewMigrator: %v", err)
	}
	defer func() { _ = m.Close() }()

	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	if _, err := m.Up(ctx); err == nil {
		t.Error("Up: expected an error")
	}
	if _, err := m.Status(ctx); err == nil {
		t.Error("Status: expected an error")
	}
}
