//go:build smoke

// Package smoke is a black-box test of the running compose stack. It talks to
// the web container (nginx, same origin as the SPA) and to the API directly.
// The auth cases are in auth_smoke_test.go and use the HTTPS listener.
package smoke

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"os"
	"strings"
	"testing"
	"time"
)

const (
	envBaseURL = "SMOKE_BASE_URL"
	envAPIURL  = "SMOKE_API_URL"

	readyTimeout  = 60 * time.Second
	readyInterval = 500 * time.Millisecond

	allowedOrigin = "http://localhost:3000" // compose default CORS_ALLOWED_ORIGINS
	otherOrigin   = "http://evil.test"
)

// TestMain waits until the API health endpoint and the web page answer 200, so
// the tests never race the container start-up (compose only waits for the
// containers to run). A variable that is not set is not waited for: the test
// that needs it fails naming it.
func TestMain(m *testing.M) {
	targets := map[string]string{
		envAPIURL:  "/api/v1/health",
		envBaseURL: "/",
	}
	for _, name := range []string{envAPIURL, envBaseURL} {
		base := strings.TrimRight(strings.TrimSpace(os.Getenv(name)), "/")
		if base == "" {
			continue
		}
		client := &http.Client{Timeout: 5 * time.Second}
		if err := waitReady(context.Background(), client, base+targets[name], readyTimeout, readyInterval); err != nil {
			fmt.Fprintf(os.Stderr, "FAIL: stack not ready (%s): %v\n", name, err)
			os.Exit(1)
		}
	}
	os.Exit(m.Run())
}

// waitReady polls GET url with client every interval until it returns 200 or
// timeout passes.
func waitReady(ctx context.Context, client *http.Client, url string, timeout, interval time.Duration) error {
	ctx, cancel := context.WithTimeout(ctx, timeout)
	defer cancel()
	var last string
	for {
		req, err := http.NewRequestWithContext(ctx, http.MethodGet, url, nil) //nolint:gosec // G704: the URL is the test operator's own SMOKE_* variable
		if err != nil {
			return fmt.Errorf("building request for %s: %w", url, err)
		}
		resp, err := client.Do(req) //nolint:gosec // G704: see above
		if err == nil {
			_ = resp.Body.Close()
			if resp.StatusCode == http.StatusOK {
				return nil
			}
			last = fmt.Sprintf("status %d", resp.StatusCode)
		} else {
			last = err.Error()
		}
		select {
		case <-ctx.Done():
			return fmt.Errorf("GET %s did not return 200 within %s (last: %s)", url, timeout, last)
		case <-time.After(interval):
		}
	}
}

// baseURL returns the named variable without a trailing slash. A missing
// variable fails the test; it never skips.
func baseURL(t *testing.T, name string) string {
	t.Helper()
	v := strings.TrimRight(strings.TrimSpace(os.Getenv(name)), "/")
	if v == "" {
		t.Fatalf("%s is not set (see README, one-time setup)", name)
	}
	return v
}

type response struct {
	status int
	header http.Header
	body   []byte
}

// get sends GET url, with an Origin header when origin is not empty.
func get(t *testing.T, url, origin string) response {
	t.Helper()
	req, err := http.NewRequestWithContext(t.Context(), http.MethodGet, url, nil)
	if err != nil {
		t.Fatalf("building request for %s: %v", url, err)
	}
	if origin != "" {
		req.Header.Set("Origin", origin)
	}
	client := &http.Client{Timeout: 10 * time.Second}
	resp, err := client.Do(req)
	if err != nil {
		t.Fatalf("GET %s: %v", url, err)
	}
	defer func() { _ = resp.Body.Close() }()
	body, err := io.ReadAll(resp.Body)
	if err != nil {
		t.Fatalf("reading body of GET %s: %v", url, err)
	}
	return response{status: resp.StatusCode, header: resp.Header, body: body}
}

func requireStatus(t *testing.T, r response, want int) {
	t.Helper()
	if r.status != want {
		t.Fatalf("status = %d, want %d; body: %s", r.status, want, r.body)
	}
}

func requireHealthOK(t *testing.T, r response) {
	t.Helper()
	requireStatus(t, r, http.StatusOK)
	var got struct {
		Status string `json:"status"`
		DB     string `json:"db"`
	}
	if err := json.Unmarshal(r.body, &got); err != nil {
		t.Fatalf("health body is not JSON: %v; body: %s", err, r.body)
	}
	if got.Status != "ok" || got.DB != "ok" {
		t.Fatalf("health = %+v, want status ok and db ok", got)
	}
}

func requireNotFoundEnvelope(t *testing.T, r response) {
	t.Helper()
	requireStatus(t, r, http.StatusNotFound)
	if ct := r.header.Get("Content-Type"); !strings.HasPrefix(ct, "application/json") {
		t.Fatalf("Content-Type = %q, want application/json; body: %s", ct, r.body)
	}
	var got struct {
		Error struct {
			Code      string `json:"code"`
			Message   string `json:"message"`
			RequestID string `json:"requestId"`
		} `json:"error"`
	}
	if err := json.Unmarshal(r.body, &got); err != nil {
		t.Fatalf("404 body is not the error envelope: %v; body: %s", err, r.body)
	}
	if got.Error.Code != "not_found" {
		t.Fatalf("error.code = %q, want not_found; body: %s", got.Error.Code, r.body)
	}
	if got.Error.Message == "" || got.Error.RequestID == "" {
		t.Fatalf("envelope lacks message or requestId: %s", r.body)
	}
}

func TestWebServesIndexHTML(t *testing.T) {
	r := get(t, baseURL(t, envBaseURL)+"/", "")
	requireStatus(t, r, http.StatusOK)
	if ct := r.header.Get("Content-Type"); !strings.HasPrefix(ct, "text/html") {
		t.Fatalf("Content-Type = %q, want text/html", ct)
	}
	if !strings.Contains(string(r.body), `<div id="root">`) {
		t.Fatalf("body does not look like the SPA index.html: %s", r.body)
	}
}

func TestWebProxiesHealthToAPI(t *testing.T) {
	requireHealthOK(t, get(t, baseURL(t, envBaseURL)+"/api/v1/health", ""))
}

func TestWebProxiesUnknownPathAsEnvelope(t *testing.T) {
	requireNotFoundEnvelope(t, get(t, baseURL(t, envBaseURL)+"/api/v1/nope", ""))
}

func TestAPIHealthCORS(t *testing.T) {
	url := baseURL(t, envAPIURL) + "/api/v1/health"

	t.Run("allowed origin is echoed", func(t *testing.T) {
		r := get(t, url, allowedOrigin)
		requireHealthOK(t, r)
		if got := r.header.Get("Access-Control-Allow-Origin"); got != allowedOrigin {
			t.Fatalf("Access-Control-Allow-Origin = %q, want %q", got, allowedOrigin)
		}
	})

	t.Run("other origin gets no CORS header", func(t *testing.T) {
		r := get(t, url, otherOrigin)
		requireHealthOK(t, r)
		if got := r.header.Get("Access-Control-Allow-Origin"); got != "" {
			t.Fatalf("Access-Control-Allow-Origin = %q, want none", got)
		}
	})
}

func TestAPIUnknownPathEnvelopeWithCORS(t *testing.T) {
	r := get(t, baseURL(t, envAPIURL)+"/api/v1/nope", allowedOrigin)
	requireNotFoundEnvelope(t, r)
	if got := r.header.Get("Access-Control-Allow-Origin"); got != allowedOrigin {
		t.Fatalf("Access-Control-Allow-Origin = %q, want %q", got, allowedOrigin)
	}
}
