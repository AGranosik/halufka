//go:build integration

package httpapi

import (
	"context"
	"errors"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/jackc/puddle/v2"

	"github.com/AGranosik/halufka/backend/internal/db"
	"github.com/AGranosik/halufka/backend/internal/testutil/dbtest"
)

func getHealth(h http.Handler) *httptest.ResponseRecorder {
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/api/v1/health", nil))
	return rec
}

func TestHealthIntegrationRealPool(t *testing.T) {
	pool, err := db.NewPool(context.Background(), db.PoolConfig{URL: dbtest.NewURL(t), MaxConns: 2})
	if err != nil {
		t.Fatalf("NewPool: %v", err)
	}
	defer pool.Close()

	h := NewRouter(Deps{Pinger: pool})
	rec := getHealth(h)
	if rec.Code != http.StatusOK || strings.TrimSpace(rec.Body.String()) != `{"status":"ok","db":"ok"}` {
		t.Fatalf("status %d body %q", rec.Code, rec.Body.String())
	}

	pool.Close()
	if err := pool.Ping(context.Background()); !errors.Is(err, puddle.ErrClosedPool) {
		t.Fatalf("Ping on closed pool = %v, want puddle.ErrClosedPool", err)
	}
	rec = getHealth(h)
	if rec.Code != http.StatusServiceUnavailable || !strings.Contains(rec.Body.String(), "db_unavailable") {
		t.Fatalf("closed pool: status %d body %q", rec.Code, rec.Body.String())
	}
}

func TestHealthIntegrationUnreachableDatabaseLeaksNothing(t *testing.T) {
	const password = "s3cr3t-sentinel"
	dsn := "postgres://halufka:" + password + "@127.0.0.1:1/halufka?sslmode=disable"
	pool, err := db.NewPool(context.Background(), db.PoolConfig{URL: dsn, MaxConns: 2})
	if err != nil {
		t.Fatalf("NewPool: %v", err)
	}
	defer pool.Close()

	logger, buf := newLogger()
	rec := getHealth(NewRouter(Deps{Pinger: pool, Logger: logger}))
	if rec.Code != http.StatusServiceUnavailable {
		t.Fatalf("status = %d", rec.Code)
	}
	for _, s := range []string{rec.Body.String(), buf.String()} {
		if strings.Contains(s, password) || strings.Contains(s, dsn) {
			t.Fatalf("secret leaked: %s", s)
		}
	}
	if !strings.Contains(buf.String(), "health: database ping failed") {
		t.Errorf("ping failure not logged: %s", buf.String())
	}
}
