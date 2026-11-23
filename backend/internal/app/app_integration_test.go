//go:build integration

package app

import (
	"bytes"
	"context"
	"net/http"
	"strings"
	"testing"
	"time"

	"github.com/AGranosik/halufka/backend/internal/testutil/dbtest"
)

func TestRunIntegrationHealthOK(t *testing.T) {
	r := startRun(t, dbtest.NewURL(t), defaultShutdownTimeout)

	status, body, _ := fetch(t, "http://"+r.addr+"/api/v1/health", nil)
	if status != http.StatusOK || strings.TrimSpace(body) != `{"status":"ok","db":"ok"}` {
		t.Fatalf("status %d body %q", status, body)
	}
	if err := r.stop(t); err != nil {
		t.Fatalf("run returned %v", err)
	}
}

func TestMigrateIntegration(t *testing.T) {
	ctx, cancel := context.WithTimeout(context.Background(), 60*time.Second)
	defer cancel()
	cfg := testConfig(dbtest.NewURL(t))

	var out bytes.Buffer
	if err := Migrate(ctx, cfg, MigrateStatus, &out); err != nil {
		t.Fatalf("status before: %v", err)
	}
	if !strings.Contains(out.String(), "0001_baseline.sql pending") {
		t.Fatalf("status before up = %q, want baseline pending", out.String())
	}

	out.Reset()
	if err := Migrate(ctx, cfg, MigrateUp, &out); err != nil {
		t.Fatalf("up: %v", err)
	}
	if !strings.Contains(out.String(), "applied 0001_baseline.sql") {
		t.Fatalf("up output = %q", out.String())
	}

	out.Reset()
	if err := Migrate(ctx, cfg, MigrateUp, &out); err != nil {
		t.Fatalf("second up: %v", err)
	}
	if !strings.Contains(out.String(), "no pending migrations") {
		t.Fatalf("second up output = %q", out.String())
	}

	out.Reset()
	if err := Migrate(ctx, cfg, MigrateStatus, &out); err != nil {
		t.Fatalf("status after: %v", err)
	}
	if !strings.Contains(out.String(), "0001_baseline.sql applied") {
		t.Fatalf("status after up = %q, want baseline applied", out.String())
	}
}
