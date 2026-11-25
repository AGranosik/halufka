package httpapi

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"regexp"
	"strings"
	"sync"
	"testing"
	"time"
)

type pingFunc func(ctx context.Context) error

func (f pingFunc) Ping(ctx context.Context) error { return f(ctx) }

func okPinger() Pinger { return pingFunc(func(context.Context) error { return nil }) }

// syncBuf is a mutex-guarded log sink.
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

func (s *syncBuf) records(t *testing.T) []map[string]any {
	t.Helper()
	var out []map[string]any
	for _, line := range strings.Split(strings.TrimSpace(s.String()), "\n") {
		if line == "" {
			continue
		}
		var m map[string]any
		if err := json.Unmarshal([]byte(line), &m); err != nil {
			t.Fatalf("log line is not JSON: %q: %v", line, err)
		}
		out = append(out, m)
	}
	return out
}

func newLogger() (*slog.Logger, *syncBuf) {
	buf := &syncBuf{}
	return slog.New(slog.NewJSONHandler(buf, &slog.HandlerOptions{Level: slog.LevelDebug})), buf
}

func do(h http.Handler, method, target string, hdr map[string]string) *httptest.ResponseRecorder {
	req := httptest.NewRequest(method, target, nil)
	for k, v := range hdr {
		req.Header.Set(k, v)
	}
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, req)
	return rec
}

type envelope struct {
	Error struct {
		Code      string `json:"code"`
		Message   string `json:"message"`
		RequestID string `json:"requestId"`
	} `json:"error"`
}

func decodeEnvelope(t *testing.T, rec *httptest.ResponseRecorder) envelope {
	t.Helper()
	var e envelope
	if err := json.Unmarshal(rec.Body.Bytes(), &e); err != nil {
		t.Fatalf("body is not an envelope: %q: %v", rec.Body.String(), err)
	}
	if e.Error.Code == "" || e.Error.Message == "" || e.Error.RequestID == "" {
		t.Fatalf("incomplete envelope: %+v", e)
	}
	if got := rec.Header().Get("Content-Type"); got != "application/json; charset=utf-8" {
		t.Fatalf("Content-Type = %q", got)
	}
	return e
}

func TestHealthOK(t *testing.T) {
	t.Parallel()
	rec := do(NewRouter(Deps{Pinger: okPinger()}), http.MethodGet, "/api/v1/health", nil)
	if rec.Code != http.StatusOK {
		t.Fatalf("status = %d", rec.Code)
	}
	if got := strings.TrimSpace(rec.Body.String()); got != `{"status":"ok","db":"ok"}` {
		t.Fatalf("body = %q", got)
	}
	if got := rec.Header().Get("Content-Type"); got != "application/json; charset=utf-8" {
		t.Fatalf("Content-Type = %q", got)
	}
}

func TestHealthPingErrors(t *testing.T) {
	t.Parallel()
	tests := []struct {
		name string
		err  error
	}{
		{"plain", errors.New("boom")},
		{"wrapped", fmt.Errorf("pinging: %w", errors.New("boom"))},
		{"deadline", context.DeadlineExceeded},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			h := NewRouter(Deps{Pinger: pingFunc(func(context.Context) error { return tt.err })})
			rec := do(h, http.MethodGet, "/api/v1/health", nil)
			if rec.Code != http.StatusServiceUnavailable {
				t.Fatalf("status = %d", rec.Code)
			}
			if got := rec.Header().Get("Retry-After"); got != "2" {
				t.Errorf("Retry-After = %q", got)
			}
			e := decodeEnvelope(t, rec)
			if e.Error.Code != "db_unavailable" {
				t.Errorf("code = %q", e.Error.Code)
			}
			if e.Error.RequestID != rec.Header().Get("X-Request-Id") {
				t.Errorf("requestId %q != header %q", e.Error.RequestID, rec.Header().Get("X-Request-Id"))
			}
		})
	}
}

func TestHealthTimeout(t *testing.T) {
	t.Parallel()
	var hadDeadline bool
	p := pingFunc(func(ctx context.Context) error {
		_, hadDeadline = ctx.Deadline()
		<-ctx.Done()
		return ctx.Err()
	})
	start := time.Now()
	rec := do(NewRouter(Deps{Pinger: p, HealthTimeout: 20 * time.Millisecond}), http.MethodGet, "/api/v1/health", nil)
	if !hadDeadline {
		t.Error("Ping context had no deadline")
	}
	if rec.Code != http.StatusServiceUnavailable {
		t.Fatalf("status = %d", rec.Code)
	}
	if time.Since(start) > 2*time.Second {
		t.Errorf("took %v", time.Since(start))
	}
}

func TestHealthDefaultTimeoutIsTwoSeconds(t *testing.T) {
	t.Parallel()
	var remaining time.Duration
	p := pingFunc(func(ctx context.Context) error {
		d, _ := ctx.Deadline()
		remaining = time.Until(d)
		return nil
	})
	do(NewRouter(Deps{Pinger: p}), http.MethodGet, "/api/v1/health", nil)
	if remaining <= time.Second || remaining > 2*time.Second {
		t.Fatalf("remaining = %v, want within (1s, 2s]", remaining)
	}
}

func TestHealthClientCancel(t *testing.T) {
	t.Parallel()
	tests := []struct {
		name string
		ret  func(ctx context.Context) error
	}{
		{"ping returns ctx error", func(ctx context.Context) error { return ctx.Err() }},
		{"ping returns nil after cancel", func(context.Context) error { return nil }},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			logger, buf := newLogger()
			ctx, cancel := context.WithCancel(context.Background())
			defer cancel()
			p := pingFunc(func(c context.Context) error {
				cancel()
				<-c.Done()
				return tt.ret(c)
			})
			req := httptest.NewRequest(http.MethodGet, "/api/v1/health", nil).WithContext(ctx)
			rec := httptest.NewRecorder()
			NewRouter(Deps{Pinger: p, Logger: logger}).ServeHTTP(rec, req)

			if rec.Body.Len() != 0 {
				t.Errorf("body = %q, want empty", rec.Body.String())
			}
			if rec.Header().Get("Content-Type") != "" || rec.Header().Get("Retry-After") != "" {
				t.Errorf("headers written for a cancelled request: %v", rec.Header())
			}
			var access map[string]any
			for _, r := range buf.records(t) {
				if r["level"] == "ERROR" {
					t.Errorf("unexpected ERROR record: %v", r)
				}
				if r["msg"] == "request" {
					access = r
				}
			}
			if access == nil {
				t.Fatal("no access log record")
			}
			if access["status"] != float64(499) || access["level"] != "INFO" {
				t.Errorf("access record = %v, want status 499 at INFO", access)
			}
		})
	}
}

func TestHealthPanic(t *testing.T) {
	t.Parallel()
	logger, buf := newLogger()
	p := pingFunc(func(context.Context) error { panic("kaboom-detail") })
	rec := do(NewRouter(Deps{Pinger: p, Logger: logger}), http.MethodGet, "/api/v1/health", nil)

	if rec.Code != http.StatusInternalServerError {
		t.Fatalf("status = %d", rec.Code)
	}
	if e := decodeEnvelope(t, rec); e.Error.Code != "internal" {
		t.Errorf("code = %q", e.Error.Code)
	}
	if strings.Contains(rec.Body.String(), "kaboom") {
		t.Error("panic text leaked into the response")
	}
	var sawPanic, sawAccess bool
	for _, r := range buf.records(t) {
		switch r["msg"] {
		case "panic recovered":
			sawPanic = true
			if r["level"] != "ERROR" || !strings.Contains(fmt.Sprint(r["stack"]), "goroutine") {
				t.Errorf("panic record = %v", r)
			}
		case "request":
			sawAccess = true
			if r["status"] != float64(500) || r["level"] != "ERROR" {
				t.Errorf("access record = %v", r)
			}
		}
	}
	if !sawPanic || !sawAccess {
		t.Errorf("panic logged: %v, access logged: %v", sawPanic, sawAccess)
	}
}

func TestRecovererRepanicsAbortHandler(t *testing.T) {
	t.Parallel()
	logger, _ := newLogger()
	h := recoverer(logger, http.HandlerFunc(func(http.ResponseWriter, *http.Request) { panic(http.ErrAbortHandler) }))
	defer func() {
		v := recover()
		if err, ok := v.(error); !ok || !errors.Is(err, http.ErrAbortHandler) {
			t.Fatalf("recovered %v, want http.ErrAbortHandler", v)
		}
	}()
	do(h, http.MethodGet, "/", nil)
	t.Fatal("expected a panic")
}

func TestRecovererAfterResponseStarted(t *testing.T) {
	t.Parallel()
	logger, buf := newLogger()
	h := requestID(accessLog(logger, recoverer(logger, http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		_, _ = w.Write([]byte("partial"))
		panic("late")
	}))))
	rec := do(h, http.MethodGet, "/", nil)
	if rec.Body.String() != "partial" {
		t.Fatalf("body = %q, want the partial body untouched", rec.Body.String())
	}
	if !strings.Contains(buf.String(), "panic recovered") {
		t.Error("panic not logged")
	}
}

func TestRouting(t *testing.T) {
	t.Parallel()
	type want struct {
		status int
		code   string
		allow  string
	}
	tests := []struct {
		method, target string
		want           want
	}{
		{http.MethodGet, "/api/v1/health", want{status: 200}},
		{http.MethodHead, "/api/v1/health", want{status: 200}},
		{http.MethodPost, "/api/v1/health", want{405, "method_not_allowed", "GET"}},
		{http.MethodPut, "/api/v1/health", want{405, "method_not_allowed", "GET"}},
		{http.MethodDelete, "/api/v1/health", want{405, "method_not_allowed", "GET"}},
		{http.MethodPatch, "/api/v1/health", want{405, "method_not_allowed", "GET"}},
		{http.MethodOptions, "/api/v1/health", want{405, "method_not_allowed", "GET"}},
		{http.MethodGet, "/", want{status: 404, code: "not_found"}},
		{http.MethodGet, "/healthz", want{status: 404, code: "not_found"}},
		{http.MethodGet, "/api/v1", want{status: 404, code: "not_found"}},
		{http.MethodGet, "/api/v1/nope", want{status: 404, code: "not_found"}},
		{http.MethodGet, "/api/v1/health/", want{status: 404, code: "not_found"}},
		{http.MethodPost, "/api/v1/nope", want{status: 404, code: "not_found"}},
	}
	h := NewRouter(Deps{Pinger: okPinger()})
	for _, tt := range tests {
		t.Run(tt.method+" "+tt.target, func(t *testing.T) {
			t.Parallel()
			rec := do(h, tt.method, tt.target, nil)
			if rec.Code != tt.want.status {
				t.Fatalf("status = %d, want %d", rec.Code, tt.want.status)
			}
			if got := rec.Header().Get("Cache-Control"); got != "no-store" {
				t.Errorf("Cache-Control = %q", got)
			}
			if rec.Header().Get("X-Request-Id") == "" {
				t.Error("missing X-Request-Id")
			}
			if got := rec.Header().Get("Allow"); got != tt.want.allow {
				t.Errorf("Allow = %q, want %q", got, tt.want.allow)
			}
			if tt.method == http.MethodHead {
				return // the recorder does not strip HEAD bodies; see TestHeadOverRealServer
			}
			if tt.want.code != "" {
				if e := decodeEnvelope(t, rec); e.Error.Code != tt.want.code {
					t.Errorf("code = %q, want %q", e.Error.Code, tt.want.code)
				}
			}
		})
	}
}

func TestNonCleanPathsRedirect(t *testing.T) {
	t.Parallel()
	h := NewRouter(Deps{Pinger: okPinger()})
	for _, target := range []string{"//api/v1/health", "/api/v1/./health"} {
		t.Run(target, func(t *testing.T) {
			t.Parallel()
			rec := do(h, http.MethodGet, target, nil)
			if rec.Code != http.StatusTemporaryRedirect {
				t.Fatalf("status = %d, want 307 (mux redirect)", rec.Code)
			}
			if !strings.HasPrefix(rec.Header().Get("Content-Type"), "text/html") {
				t.Errorf("Content-Type = %q", rec.Header().Get("Content-Type"))
			}
			if rec.Header().Get("X-Request-Id") == "" || rec.Header().Get("Cache-Control") != "no-store" {
				t.Errorf("headers = %v", rec.Header())
			}
		})
	}
}

func TestRequestID(t *testing.T) {
	t.Parallel()
	h := NewRouter(Deps{Pinger: okPinger()})
	hex32 := regexp.MustCompile(`^[0-9a-f]{32}$`)

	t.Run("generated", func(t *testing.T) {
		t.Parallel()
		rec := do(h, http.MethodGet, "/api/v1/health", nil)
		if id := rec.Header().Get("X-Request-Id"); !hex32.MatchString(id) {
			t.Fatalf("id = %q", id)
		}
	})
	for _, id := range []string{"abc-123", strings.Repeat("a", 64)} {
		t.Run("reused "+id[:3], func(t *testing.T) {
			t.Parallel()
			rec := do(h, http.MethodGet, "/api/v1/health", map[string]string{"X-Request-Id": id})
			if got := rec.Header().Get("X-Request-Id"); got != id {
				t.Fatalf("id = %q, want %q", got, id)
			}
		})
	}
	for name, id := range map[string]string{
		"too long":   strings.Repeat("a", 65),
		"space":      "a b",
		"underscore": "a_b",
		"empty":      "",
		"unicode":    "café",
	} {
		t.Run("replaced "+name, func(t *testing.T) {
			t.Parallel()
			hdr := map[string]string{}
			if id != "" {
				hdr["X-Request-Id"] = id
			}
			rec := do(h, http.MethodGet, "/api/v1/health", hdr)
			if got := rec.Header().Get("X-Request-Id"); !hex32.MatchString(got) {
				t.Fatalf("id = %q, want a generated one", got)
			}
		})
	}
	t.Run("on 503 and 500", func(t *testing.T) {
		t.Parallel()
		fail := NewRouter(Deps{Pinger: pingFunc(func(context.Context) error { return errors.New("x") })})
		boom := NewRouter(Deps{Pinger: pingFunc(func(context.Context) error { panic("x") })})
		for _, hh := range []http.Handler{fail, boom} {
			rec := do(hh, http.MethodGet, "/api/v1/health", nil)
			if rec.Header().Get("X-Request-Id") == "" || rec.Header().Get("Cache-Control") != "no-store" {
				t.Errorf("status %d headers = %v", rec.Code, rec.Header())
			}
		}
	})
}

func TestCORS(t *testing.T) {
	t.Parallel()
	const allowed = "http://localhost:3000"
	other := "https://app.example.test"

	t.Run("empty config sends nothing", func(t *testing.T) {
		t.Parallel()
		rec := do(NewRouter(Deps{Pinger: okPinger()}), http.MethodGet, "/api/v1/health", map[string]string{"Origin": allowed})
		if got := rec.Header().Get("Access-Control-Allow-Origin"); got != "" {
			t.Fatalf("ACAO = %q", got)
		}
	})

	h := NewRouter(Deps{Pinger: okPinger(), CORSAllowedOrigins: []string{allowed, other}})
	t.Run("exact match", func(t *testing.T) {
		t.Parallel()
		for _, o := range []string{allowed, other} {
			rec := do(h, http.MethodGet, "/api/v1/health", map[string]string{"Origin": o})
			if got := rec.Header().Get("Access-Control-Allow-Origin"); got != o {
				t.Errorf("ACAO = %q, want %q", got, o)
			}
			if got := rec.Header().Get("Vary"); got != "Origin" {
				t.Errorf("Vary = %q", got)
			}
			if _, ok := rec.Header()["Access-Control-Allow-Credentials"]; ok {
				t.Error("Access-Control-Allow-Credentials must never be sent")
			}
		}
	})
	for name, o := range map[string]string{
		"other host":     "http://evil.test",
		"other scheme":   "https://localhost:3000",
		"other port":     "http://localhost:3001",
		"trailing slash": allowed + "/",
		"case change":    "http://LOCALHOST:3000",
		"null":           "null",
		"none":           "",
	} {
		t.Run("no match "+name, func(t *testing.T) {
			t.Parallel()
			hdr := map[string]string{}
			if o != "" {
				hdr["Origin"] = o
			}
			rec := do(h, http.MethodGet, "/api/v1/health", hdr)
			if got := rec.Header().Get("Access-Control-Allow-Origin"); got != "" {
				t.Fatalf("ACAO = %q, want none", got)
			}
		})
	}
	t.Run("on error responses", func(t *testing.T) {
		t.Parallel()
		fail := NewRouter(Deps{
			Pinger:             pingFunc(func(context.Context) error { return errors.New("x") }),
			CORSAllowedOrigins: []string{allowed},
		})
		boom := NewRouter(Deps{
			Pinger:             pingFunc(func(context.Context) error { panic("x") }),
			CORSAllowedOrigins: []string{allowed},
		})
		cases := []struct {
			h      http.Handler
			method string
			target string
			status int
		}{
			{h, http.MethodGet, "/nope", 404},
			{h, http.MethodPost, "/api/v1/health", 405},
			{fail, http.MethodGet, "/api/v1/health", 503},
			{boom, http.MethodGet, "/api/v1/health", 500},
			{h, http.MethodGet, "/api/v1/health", 200},
		}
		for _, c := range cases {
			rec := do(c.h, c.method, c.target, map[string]string{"Origin": allowed})
			if rec.Code != c.status {
				t.Errorf("%s %s status = %d, want %d", c.method, c.target, rec.Code, c.status)
			}
			if got := rec.Header().Get("Access-Control-Allow-Origin"); got != allowed {
				t.Errorf("status %d ACAO = %q", rec.Code, got)
			}
		}
	})
}

func TestAccessLog(t *testing.T) {
	t.Parallel()
	logger, buf := newLogger()
	h := NewRouter(Deps{Pinger: okPinger(), Logger: logger})
	do(h, http.MethodGet, "/api/v1/health?secret=1", map[string]string{"X-Request-Id": "rid-1"})

	recs := buf.records(t)
	if len(recs) != 1 {
		t.Fatalf("got %d log records, want 1: %s", len(recs), buf.String())
	}
	r := recs[0]
	for _, k := range []string{"time", "level", "msg", "request_id", "method", "path", "route", "status", "duration_ms"} {
		if _, ok := r[k]; !ok {
			t.Errorf("missing key %q in %v", k, r)
		}
	}
	if r["request_id"] != "rid-1" || r["method"] != "GET" || r["path"] != "/api/v1/health" || r["status"] != float64(200) || r["level"] != "INFO" {
		t.Errorf("record = %v", r)
	}
	if r["route"] != "GET /api/v1/health" {
		t.Errorf("route = %v, want the mux pattern", r["route"])
	}
	if strings.Contains(buf.String(), "secret") {
		t.Error("query string logged")
	}
}

func TestAccessLogRoute(t *testing.T) {
	t.Parallel()
	tests := []struct {
		name   string
		method string
		target string
		route  string
	}{
		{"matched route is its pattern", http.MethodGet, "/api/v1/health", "GET /api/v1/health"},
		{"HEAD matches the GET pattern", http.MethodHead, "/api/v1/health", "GET /api/v1/health"},
		{"method mismatch logs the path pattern", http.MethodPost, "/api/v1/health", "/api/v1/health"},
		{"unknown path is unmatched", http.MethodGet, "/api/v1/nope", "unmatched"},
		{"catch-all is unmatched", http.MethodGet, "/", "unmatched"},
		{"non-clean path redirect keys the pattern it leads to", http.MethodGet, "//api/v1/health", "GET /api/v1/health"},
		{"non-clean path to an unknown route is unmatched", http.MethodGet, "//api/v1/nope", "unmatched"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			logger, buf := newLogger()
			do(NewRouter(Deps{Pinger: okPinger(), Logger: logger}), tt.method, tt.target, nil)
			recs := buf.records(t)
			if len(recs) != 1 {
				t.Fatalf("got %d log records, want 1: %s", len(recs), buf.String())
			}
			if got := recs[0]["route"]; got != tt.route {
				t.Fatalf("route = %v, want %q", got, tt.route)
			}
		})
	}
}

func TestHealthLogsPingErrorWithRequestID(t *testing.T) {
	t.Parallel()
	logger, buf := newLogger()
	p := pingFunc(func(context.Context) error { return errors.New("dial failed") })
	do(NewRouter(Deps{Pinger: p, Logger: logger}), http.MethodGet, "/api/v1/health", map[string]string{"X-Request-Id": "rid-2"})
	var found bool
	for _, r := range buf.records(t) {
		if r["level"] == "WARN" && r["request_id"] == "rid-2" && strings.Contains(fmt.Sprint(r["error"]), "dial failed") {
			found = true
		}
		if r["msg"] == "request" && (r["status"] != float64(503) || r["level"] != "ERROR") {
			t.Errorf("access record = %v", r)
		}
	}
	if !found {
		t.Errorf("no WARN record with request id and error: %s", buf.String())
	}
}

func TestStatusRecorder(t *testing.T) {
	t.Parallel()
	inner := httptest.NewRecorder()
	rec := &statusRecorder{ResponseWriter: inner, status: http.StatusOK}
	if rec.Unwrap() != http.ResponseWriter(inner) {
		t.Error("Unwrap does not return the wrapped writer")
	}
	rec.WriteHeader(http.StatusTeapot)
	rec.WriteHeader(http.StatusBadGateway) // ignored by net/http; the recorder must keep the first
	if rec.status != http.StatusTeapot {
		t.Errorf("status = %d, want first WriteHeader to win", rec.status)
	}

	bare := &statusRecorder{ResponseWriter: httptest.NewRecorder(), status: http.StatusOK}
	if _, err := bare.Write([]byte("x")); err != nil {
		t.Fatalf("Write: %v", err)
	}
	if !bare.wrote || bare.status != http.StatusOK {
		t.Errorf("wrote=%v status=%d", bare.wrote, bare.status)
	}
}

func TestNewRouterNilLoggerDoesNotPanic(t *testing.T) {
	t.Parallel()
	rec := do(NewRouter(Deps{Pinger: okPinger()}), http.MethodGet, "/nope", nil)
	if rec.Code != http.StatusNotFound {
		t.Fatalf("status = %d", rec.Code)
	}
}

func TestHeadOverRealServer(t *testing.T) {
	t.Parallel()
	srv := httptest.NewServer(NewRouter(Deps{Pinger: okPinger()}))
	defer srv.Close()

	resp, err := http.Head(srv.URL + "/api/v1/health")
	if err != nil {
		t.Fatalf("HEAD: %v", err)
	}
	defer func() { _ = resp.Body.Close() }()
	if resp.StatusCode != http.StatusOK {
		t.Fatalf("status = %d", resp.StatusCode)
	}
	if resp.Header.Get("X-Request-Id") == "" || resp.Header.Get("Cache-Control") != "no-store" {
		t.Errorf("headers = %v", resp.Header)
	}
}
