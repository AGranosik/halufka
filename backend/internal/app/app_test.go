package app

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"io"
	"log/slog"
	"net"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/AGranosik/halufka/backend/internal/config"
)

const secret = "s3cr3t-sentinel"

type syncBuf struct {
	mu sync.Mutex
	b  bytes.Buffer
}

func (s *syncBuf) Write(p []byte) (int, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.b.Write(p)
}

func (s *syncBuf) String() string {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.b.String()
}

// dsn builds a test DSN from parts so no credential literal sits in the source.
func dsn(hostport string) string {
	return "postgres://halufka:" + secret + "@" + hostport + "/halufka?sslmode=disable"
}

func testConfig(databaseURL string) config.Config {
	return config.Config{
		DatabaseURL:        databaseURL,
		HTTPAddr:           "127.0.0.1:0",
		CORSAllowedOrigins: []string{"http://localhost:3000"},
		DBMaxConns:         2,
		LogLevel:           slog.LevelDebug,
	}
}

// stalledDB is a TCP server that accepts connections and never answers, so a
// Ping against it blocks until its deadline. accepted is closed on the first
// connection.
func stalledDB(t *testing.T) (hostport string, accepted <-chan struct{}) {
	t.Helper()
	ln, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatalf("listen: %v", err)
	}
	first := make(chan struct{})
	var (
		mu    sync.Mutex
		conns []net.Conn
		once  sync.Once
	)
	go func() {
		for {
			c, err := ln.Accept()
			if err != nil {
				return
			}
			mu.Lock()
			conns = append(conns, c)
			mu.Unlock()
			once.Do(func() { close(first) })
		}
	}()
	t.Cleanup(func() {
		_ = ln.Close()
		mu.Lock()
		defer mu.Unlock()
		for _, c := range conns {
			_ = c.Close()
		}
	})
	return ln.Addr().String(), first
}

// closedPort returns host:port of a port nothing listens on.
func closedPort(t *testing.T) string {
	t.Helper()
	ln, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatalf("listen: %v", err)
	}
	addr := ln.Addr().String()
	if err := ln.Close(); err != nil {
		t.Fatalf("close: %v", err)
	}
	return addr
}

type runner struct {
	addr   string
	cancel context.CancelFunc
	done   chan error
	logs   *syncBuf
}

// startRun starts run on a :0 listener. The cleanup cancels and waits, so no
// goroutine outlives the test.
func startRun(t *testing.T, databaseURL string, shutdown time.Duration) *runner {
	t.Helper()
	ln, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatalf("listen: %v", err)
	}
	logs := &syncBuf{}
	ctx, cancel := context.WithCancel(context.Background())
	r := &runner{addr: ln.Addr().String(), cancel: cancel, done: make(chan error, 1), logs: logs}
	go func() {
		r.done <- run(ctx, testConfig(databaseURL), ln, NewLogger(logs, slog.LevelDebug), shutdown)
	}()
	t.Cleanup(func() {
		cancel()
		select {
		case err := <-r.done:
			t.Logf("run exited: %v", err)
		case <-time.After(15 * time.Second):
			t.Error("run did not return on cleanup")
		}
	})
	return r
}

func (r *runner) stop(t *testing.T) error {
	t.Helper()
	r.cancel()
	select {
	case err := <-r.done:
		r.done <- err // keep it readable for the cleanup
		return err
	case <-time.After(15 * time.Second):
		t.Fatal("run did not return")
		return nil
	}
}

func tryGet(url string, hdr map[string]string) (status int, body string, h http.Header, err error) {
	req, err := http.NewRequestWithContext(context.Background(), http.MethodGet, url, nil)
	if err != nil {
		return 0, "", nil, err
	}
	for k, v := range hdr {
		req.Header.Set(k, v)
	}
	resp, err := (&http.Client{Timeout: 15 * time.Second}).Do(req)
	if err != nil {
		return 0, "", nil, err
	}
	defer func() { _ = resp.Body.Close() }()
	b, err := io.ReadAll(resp.Body)
	if err != nil {
		return 0, "", nil, err
	}
	return resp.StatusCode, string(b), resp.Header, nil
}

func fetch(t *testing.T, url string, hdr map[string]string) (status int, body string, h http.Header) {
	t.Helper()
	status, body, h, err := tryGet(url, hdr)
	if err != nil {
		t.Fatalf("GET %s: %v", url, err)
	}
	return status, body, h
}

func TestRunServesDuringDatabaseOutage(t *testing.T) {
	t.Parallel()
	r := startRun(t, dsn(closedPort(t)), defaultShutdownTimeout)

	status, body, hdr := fetch(t, "http://"+r.addr+"/api/v1/health", map[string]string{"Origin": "http://localhost:3000"})
	if status != http.StatusServiceUnavailable || !strings.Contains(body, `"db_unavailable"`) {
		t.Fatalf("health: status %d body %q", status, body)
	}
	if hdr.Get("Access-Control-Allow-Origin") != "http://localhost:3000" {
		t.Errorf("CORS wiring missing: %v", hdr)
	}
	status, body, _ = fetch(t, "http://"+r.addr+"/api/v1/nope", nil)
	if status != http.StatusNotFound || !strings.Contains(body, `"not_found"`) {
		t.Fatalf("nope: status %d body %q", status, body)
	}

	if err := r.stop(t); err != nil {
		t.Fatalf("run returned %v, want nil", err)
	}
	if c, err := net.DialTimeout("tcp", r.addr, time.Second); err == nil {
		_ = c.Close()
		t.Error("listener still accepting after shutdown")
	}

	// The access log goes through NewLogger: "ts", not "time".
	var sawRequest bool
	for _, line := range strings.Split(strings.TrimSpace(r.logs.String()), "\n") {
		var m map[string]any
		if err := json.Unmarshal([]byte(line), &m); err != nil {
			t.Fatalf("log line is not JSON: %q", line)
		}
		if _, ok := m["time"]; ok {
			t.Errorf("record has time key: %v", m)
		}
		if _, ok := m["ts"]; !ok {
			t.Errorf("record has no ts key: %v", m)
		}
		if m["msg"] == "request" {
			sawRequest = true
		}
	}
	if !sawRequest {
		t.Errorf("no access log line: %s", r.logs.String())
	}
	if strings.Contains(r.logs.String(), secret) {
		t.Error("password in logs")
	}
}

func TestRunDrainsInFlightRequests(t *testing.T) {
	t.Parallel()
	hostport, accepted := stalledDB(t)
	r := startRun(t, dsn(hostport), defaultShutdownTimeout)

	type result struct {
		status int
		body   string
		err    error
	}
	got := make(chan result, 1)
	go func() {
		status, body, _, err := tryGet("http://"+r.addr+"/api/v1/health", nil)
		got <- result{status, body, err}
	}()

	select {
	case <-accepted: // the handler is now inside Ping
	case <-time.After(10 * time.Second):
		t.Fatal("request never reached the database")
	}
	r.cancel()

	select {
	case res := <-got:
		if res.err != nil {
			t.Fatalf("in-flight request failed: %v", res.err)
		}
		if res.status != http.StatusServiceUnavailable || !strings.Contains(res.body, "db_unavailable") {
			t.Fatalf("in-flight request: status %d body %q, want a normal 503 after the drain", res.status, res.body)
		}
	case <-time.After(15 * time.Second):
		t.Fatal("in-flight request never finished")
	}
	if err := r.stop(t); err != nil {
		t.Fatalf("run returned %v, want nil after a clean drain", err)
	}
}

func TestRunForcedShutdownWhenDrainTimesOut(t *testing.T) {
	t.Parallel()
	hostport, accepted := stalledDB(t)
	r := startRun(t, dsn(hostport), 100*time.Millisecond)

	clientDone := make(chan error, 1)
	go func() {
		_, _, _, err := tryGet("http://"+r.addr+"/api/v1/health", nil)
		clientDone <- err
	}()
	select {
	case <-accepted:
	case <-time.After(10 * time.Second):
		t.Fatal("request never reached the database")
	}
	r.cancel()

	var err error
	select {
	case err = <-r.done:
		r.done <- err
	case <-time.After(15 * time.Second):
		t.Fatal("run did not return")
	}
	if !errors.Is(err, context.DeadlineExceeded) {
		t.Fatalf("run returned %v, want an error wrapping context.DeadlineExceeded", err)
	}
	select {
	case cerr := <-clientDone:
		if cerr == nil {
			t.Error("client got a response; the connection should have been force-closed")
		}
	case <-time.After(15 * time.Second):
		t.Fatal("client call never finished")
	}
	// The handler may still be inside Ping; logs are mutex-guarded and the
	// client has finished, so reading them now is safe.
	if strings.Contains(r.logs.String(), secret) {
		t.Error("password in logs")
	}
}

func TestRunReturnsErrorWhenServeFails(t *testing.T) {
	t.Parallel()
	ln, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatalf("listen: %v", err)
	}
	if err := ln.Close(); err != nil {
		t.Fatalf("close: %v", err)
	}
	logs := &syncBuf{}
	done := make(chan error, 1)
	go func() {
		done <- run(context.Background(), testConfig(dsn(closedPort(t))), ln, NewLogger(logs, slog.LevelInfo), time.Second)
	}()
	select {
	case err := <-done:
		if err == nil {
			t.Fatal("expected an error")
		}
	case <-time.After(10 * time.Second):
		t.Fatal("run did not return")
	}
}

func TestRunGarbageDatabaseURL(t *testing.T) {
	t.Parallel()
	ln, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatalf("listen: %v", err)
	}
	err = run(context.Background(), testConfig("postgres://halufka:"+secret+"@127.0.0.1:notaport/x"), ln,
		NewLogger(io.Discard, slog.LevelInfo), time.Second)
	if err == nil {
		t.Fatal("expected an error")
	}
	if strings.Contains(err.Error(), secret) {
		t.Errorf("error leaks the password: %v", err)
	}
	if _, aerr := ln.Accept(); aerr == nil {
		t.Error("listener was left open")
	}
}

func TestRunExportedUsesDefaults(t *testing.T) {
	t.Parallel()
	ln, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatalf("listen: %v", err)
	}
	ctx, cancel := context.WithCancel(context.Background())
	done := make(chan error, 1)
	go func() { done <- Run(ctx, testConfig(dsn(closedPort(t))), ln) }()
	status, _, _ := fetch(t, "http://"+ln.Addr().String()+"/api/v1/nope", nil)
	if status != http.StatusNotFound {
		t.Errorf("status = %d", status)
	}
	cancel()
	select {
	case err := <-done:
		if err != nil {
			t.Fatalf("Run: %v", err)
		}
	case <-time.After(15 * time.Second):
		t.Fatal("Run did not return")
	}
}

func TestNewServerTimeouts(t *testing.T) {
	t.Parallel()
	srv := newServer(http.NotFoundHandler(), NewLogger(io.Discard, slog.LevelInfo))
	if srv.ReadHeaderTimeout != 5*time.Second || srv.ReadTimeout != 10*time.Second ||
		srv.WriteTimeout != 15*time.Second || srv.IdleTimeout != 60*time.Second {
		t.Errorf("timeouts = %v %v %v %v", srv.ReadHeaderTimeout, srv.ReadTimeout, srv.WriteTimeout, srv.IdleTimeout)
	}
	if srv.BaseContext != nil {
		t.Error("BaseContext must stay unset so requests outlive the shutdown signal")
	}
	if srv.ErrorLog == nil {
		t.Error("ErrorLog not routed to slog")
	}
}

func TestHealthcheck(t *testing.T) {
	t.Parallel()
	statusServer := func(code int) *httptest.Server {
		return httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			if r.URL.Path != "/api/v1/health" {
				http.NotFound(w, r)
				return
			}
			w.WriteHeader(code)
		}))
	}
	portOf := func(s *httptest.Server) string {
		_, p, _ := net.SplitHostPort(strings.TrimPrefix(s.URL, "http://"))
		return p
	}

	ok := statusServer(http.StatusOK)
	t.Cleanup(ok.Close)
	unavailable := statusServer(http.StatusServiceUnavailable)
	t.Cleanup(unavailable.Close)
	slow := httptest.NewServer(http.HandlerFunc(func(_ http.ResponseWriter, r *http.Request) { <-r.Context().Done() }))
	t.Cleanup(slow.Close)
	dead := closedPort(t)
	_, deadPort, _ := net.SplitHostPort(dead)

	tests := []struct {
		name    string
		addr    string
		timeout time.Duration
		wantErr bool
	}{
		{"200 with :port", ":" + portOf(ok), time.Second, false},
		{"200 with 0.0.0.0:port", "0.0.0.0:" + portOf(ok), time.Second, false},
		{"200 with 127.0.0.1:port", "127.0.0.1:" + portOf(ok), time.Second, false},
		{"503", ":" + portOf(unavailable), time.Second, true},
		{"nothing listening", ":" + deadPort, time.Second, true},
		{"slow server hits the deadline", ":" + portOf(slow), 100 * time.Millisecond, true},
		{"garbage", "garbage", time.Second, true},
		{"non-numeric port", ":abc", time.Second, true},
		{"empty port", "localhost:", time.Second, true},
		{"port out of range", ":99999", time.Second, true},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			ctx, cancel := context.WithTimeout(context.Background(), tt.timeout)
			defer cancel()
			err := Healthcheck(ctx, tt.addr)
			if (err != nil) != tt.wantErr {
				t.Fatalf("err = %v, wantErr %v", err, tt.wantErr)
			}
		})
	}
}

func TestParseMigrateArgs(t *testing.T) {
	t.Parallel()
	for _, c := range []MigrateCmd{MigrateUp, MigrateStatus} {
		t.Run(string(c), func(t *testing.T) {
			t.Parallel()
			got, err := ParseMigrateArgs([]string{string(c)})
			if err != nil || got != c {
				t.Fatalf("got %q, %v", got, err)
			}
		})
	}
	bad := map[string][]string{
		"down":       {"down"},
		"empty":      nil,
		"unknown":    {"sideways"},
		"extra args": {"up", "now"},
		"blank":      {""},
	}
	for name, args := range bad {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			if _, err := ParseMigrateArgs(args); !errors.Is(err, ErrUsage) {
				t.Fatalf("err = %v, want ErrUsage", err)
			}
		})
	}
}

func TestMigrateErrors(t *testing.T) {
	t.Parallel()
	ctx, cancel := context.WithTimeout(context.Background(), 20*time.Second)
	t.Cleanup(cancel) // not defer: parallel subtests run after this function returns

	t.Run("unreachable database", func(t *testing.T) {
		t.Parallel()
		for _, cmd := range []MigrateCmd{MigrateUp, MigrateStatus} {
			var out bytes.Buffer
			if err := Migrate(ctx, testConfig(dsn(closedPort(t))), cmd, &out); err == nil {
				t.Errorf("%s: expected an error", cmd)
			}
		}
	})
	t.Run("unknown command", func(t *testing.T) {
		t.Parallel()
		err := Migrate(ctx, testConfig(dsn(closedPort(t))), MigrateCmd("down"), io.Discard)
		if !errors.Is(err, ErrUsage) {
			t.Fatalf("err = %v, want ErrUsage", err)
		}
	})
	t.Run("garbage url", func(t *testing.T) {
		t.Parallel()
		err := Migrate(ctx, testConfig("postgres://halufka:"+secret+"@127.0.0.1:notaport/x"), MigrateUp, io.Discard)
		if err == nil || strings.Contains(err.Error(), secret) {
			t.Fatalf("err = %v", err)
		}
	})
}

func TestNewLogger(t *testing.T) {
	t.Parallel()
	var buf bytes.Buffer
	l := NewLogger(&buf, slog.LevelWarn)
	l.Info("hidden")
	l.Warn("shown", "k", "v")

	lines := strings.Split(strings.TrimSpace(buf.String()), "\n")
	if len(lines) != 1 {
		t.Fatalf("got %d lines: %q", len(lines), buf.String())
	}
	var m map[string]any
	if err := json.Unmarshal([]byte(lines[0]), &m); err != nil {
		t.Fatalf("not JSON: %v", err)
	}
	if _, ok := m["ts"]; !ok {
		t.Errorf("no ts key: %v", m)
	}
	if _, ok := m["time"]; ok {
		t.Errorf("time key present: %v", m)
	}
	if m["level"] != "WARN" || m["msg"] != "shown" || m["k"] != "v" {
		t.Errorf("record = %v", m)
	}
}
