package httpapi

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/AGranosik/halufka/backend/internal/account"
	"github.com/AGranosik/halufka/backend/internal/ratelimit"
	"github.com/AGranosik/halufka/backend/internal/reset"
	"github.com/AGranosik/halufka/backend/internal/session"
)

const (
	testOriginURL = "http://" + testHost
	testResetKey  = "Qz8vT1mX0bR4kN7pL2wE9sA6dF3gH5jK1cV0uY8iO4P"
)

// fakeResets is an in-memory PasswordResets. Each field sets what its method returns.
type fakeResets struct {
	checkErr    error
	completeErr error
	startErr    error
	cancelErr   error
	deleteErr   error
	deleteOK    bool

	lastStartID    int64
	lastCancelID   int64
	lastDeleteWho  int64
	lastDeleteUser int64
}

func (f *fakeResets) StartReset(_ context.Context, userID int64) (string, error) {
	f.lastStartID = userID
	if f.startErr != nil {
		return "", f.startErr
	}
	return testResetKey, nil
}

func (f *fakeResets) CancelReset(_ context.Context, userID int64) error {
	f.lastCancelID = userID
	return f.cancelErr
}

func (f *fakeResets) DeleteUser(_ context.Context, actorID, targetID int64) (bool, error) {
	f.lastDeleteWho, f.lastDeleteUser = actorID, targetID
	if f.deleteErr != nil {
		return false, f.deleteErr
	}
	if actorID == targetID {
		return false, reset.ErrSelfDelete
	}
	return f.deleteOK, nil
}

func (f *fakeResets) Check(_ context.Context, _, _, _, _ string) error { return f.checkErr }

func (f *fakeResets) Complete(_ context.Context, _, _, _, _, _ string) error { return f.completeErr }

// resetRouter wires the reset and admin action routes to the fakes.
func resetRouter(res PasswordResets, limiter RateLimiter, logger *slog.Logger) http.Handler {
	sessions := &fakeResolver{users: map[string]session.User{
		adminToken:  {ID: 1, Login: "peter_h", Name: "Peter", Surname: "Hall", IsAdmin: true},
		memberToken: {ID: 2, Login: loginUser, Name: "Anna", Surname: "Kovacs", IsAdmin: false},
	}}
	return NewRouter(Deps{
		Pinger:   okPinger(),
		Logger:   logger,
		Limiter:  limiter,
		Resolver: sessions,
		Resets:   res,
	})
}

// resetRequest builds a request from the test peer. Data-changing requests carry
// the test origin unless withOrigin is false.
func resetRequest(method, target, cookie, body string, withOrigin bool) *http.Request {
	req := httptest.NewRequest(method, target, strings.NewReader(body))
	req.Host = testHost
	req.RemoteAddr = testPeer
	req.Header.Set("Content-Type", "application/json")
	if withOrigin {
		req.Header.Set("Origin", testOriginURL)
	}
	if cookie != "" {
		req.Header.Set("Cookie", session.CookieName+"="+cookie)
	}
	return req
}

const checkBody = `{"token":"` + testResetKey + `","login":"anna_k","name":"Jose","surname":"Nunez"}`

func TestResetCheckStatuses(t *testing.T) {
	t.Parallel()
	tests := []struct {
		name    string
		err     error
		limited bool
		status  int
		code    string
	}{
		{name: "right details", status: http.StatusNoContent},
		{name: "unknown or used link", err: reset.ErrLinkInvalid, status: http.StatusNotFound, code: "not_found"},
		{name: "wrong details", err: reset.ErrIdentityMismatch, status: http.StatusUnauthorized, code: "invalid_credentials"},
		{name: "too many attempts", limited: true, status: http.StatusTooManyRequests, code: "rate_limited"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			limiter := newFakeLimiter()
			limiter.allowed = !tt.limited
			limiter.retry = 90 * time.Second
			rec := serve(resetRouter(&fakeResets{checkErr: tt.err}, limiter, nil),
				resetRequest(http.MethodPost, resetCheckPath, "", checkBody, true))

			if rec.Code != tt.status {
				t.Fatalf("status = %d, want %d; body %q", rec.Code, tt.status, rec.Body.String())
			}
			if tt.code != "" {
				assertRefusedError(t, rec, tt.status, tt.code, "")
			}
			if tt.limited && rec.Header().Get("Retry-After") != "90" {
				t.Errorf("Retry-After = %q, want 90", rec.Header().Get("Retry-After"))
			}
			if errors.Is(tt.err, reset.ErrIdentityMismatch) && (limiter.failures != 1 || limiter.endpoint != ratelimit.ResetCheck) {
				t.Errorf("failures = %d on %q, want one failure on reset_check", limiter.failures, limiter.endpoint)
			}
		})
	}
}

func TestResetCompleteStatuses(t *testing.T) {
	t.Parallel()
	body := `{"token":"` + testResetKey + `","login":"anna_k","name":"Jose","surname":"Nunez","password":"fresh-pass-2"}`
	tests := []struct {
		name   string
		err    error
		status int
		code   string
	}{
		{name: "completed", status: http.StatusNoContent},
		{name: "link no longer open", err: reset.ErrLinkInvalid, status: http.StatusNotFound, code: "not_found"},
		{name: "wrong details", err: reset.ErrIdentityMismatch, status: http.StatusUnauthorized, code: "invalid_credentials"},
		{name: "current password", err: reset.ErrSamePassword, status: http.StatusBadRequest, code: "validation_failed"},
		{name: "password breaks the rules", err: account.ValidationError{Field: account.FieldPassword, Code: account.CodeLength}, status: http.StatusBadRequest, code: "validation_failed"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			limiter := newFakeLimiter()
			rec := serve(resetRouter(&fakeResets{completeErr: tt.err}, limiter, nil),
				resetRequest(http.MethodPost, resetCompletePath, "", body, true))

			if rec.Code != tt.status {
				t.Fatalf("status = %d, want %d; body %q", rec.Code, tt.status, rec.Body.String())
			}
			if tt.code != "" {
				var got struct {
					Error struct {
						Code string `json:"code"`
					} `json:"error"`
				}
				if err := json.NewDecoder(rec.Body).Decode(&got); err != nil || got.Error.Code != tt.code {
					t.Errorf("error code = %q (err %v), want %q", got.Error.Code, err, tt.code)
				}
			}
			if errors.Is(tt.err, reset.ErrIdentityMismatch) && (limiter.failures != 1 || limiter.endpoint != ratelimit.ResetComplete) {
				t.Errorf("failures = %d on %q, want one failure on reset_complete", limiter.failures, limiter.endpoint)
			}
		})
	}
}

func TestResetRoutesRefuseAForeignOrigin(t *testing.T) {
	t.Parallel()
	router := resetRouter(&fakeResets{}, newFakeLimiter(), nil)
	tests := []struct {
		name, method, target, cookie, body string
	}{
		{name: "check", method: http.MethodPost, target: resetCheckPath, body: checkBody},
		{name: "complete", method: http.MethodPost, target: resetCompletePath, body: checkBody},
		{name: "admin start", method: http.MethodPost, target: "/api/v1/admin/users/2/password-reset", cookie: adminToken},
		{name: "admin cancel", method: http.MethodDelete, target: "/api/v1/admin/users/2/password-reset", cookie: adminToken},
		{name: "admin delete", method: http.MethodDelete, target: "/api/v1/admin/users/2", cookie: adminToken},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			rec := serve(router, resetRequest(tt.method, tt.target, tt.cookie, tt.body, false))
			assertRefusedError(t, rec, http.StatusForbidden, "origin_forbidden", msgOriginRefused)
		})
	}
}

func TestAdminStartReturnsTheLinkWithTokenAfterTheFragment(t *testing.T) {
	t.Parallel()
	res := &fakeResets{}
	rec := serve(resetRouter(res, newFakeLimiter(), nil),
		resetRequest(http.MethodPost, "/api/v1/admin/users/2/password-reset", adminToken, "", true))

	if rec.Code != http.StatusOK {
		t.Fatalf("status = %d, want 200; body %q", rec.Code, rec.Body.String())
	}
	if got := rec.Header().Get("Cache-Control"); got != "no-store" {
		t.Errorf("Cache-Control = %q, want no-store", got)
	}
	var got resetLinkBody
	if err := json.NewDecoder(rec.Body).Decode(&got); err != nil {
		t.Fatalf("decode: %v", err)
	}
	want := testOriginURL + "/reset#" + testResetKey
	if got.ResetLink != want {
		t.Errorf("resetLink = %q, want %q", got.ResetLink, want)
	}
	if res.lastStartID != 2 {
		t.Errorf("reset started for user %d, want 2", res.lastStartID)
	}
}

func TestAdminStartUnknownUserIsNotFound(t *testing.T) {
	t.Parallel()
	res := &fakeResets{startErr: account.ErrUserNotFound}
	rec := serve(resetRouter(res, newFakeLimiter(), nil),
		resetRequest(http.MethodPost, "/api/v1/admin/users/99/password-reset", adminToken, "", true))

	assertRefusedError(t, rec, http.StatusNotFound, "not_found", msgUserNotFound)
}

func TestAdminResetAndDeleteRoutesRefuseNonAdmins(t *testing.T) {
	t.Parallel()
	router := resetRouter(&fakeResets{}, newFakeLimiter(), nil)
	tests := []struct {
		name, method, target, cookie string
		status                       int
		code                         string
	}{
		{name: "start without a session", method: http.MethodPost, target: "/api/v1/admin/users/2/password-reset", status: http.StatusUnauthorized, code: "unauthenticated"},
		{name: "start by a member", method: http.MethodPost, target: "/api/v1/admin/users/2/password-reset", cookie: memberToken, status: http.StatusForbidden, code: "forbidden"},
		{name: "cancel by a member", method: http.MethodDelete, target: "/api/v1/admin/users/2/password-reset", cookie: memberToken, status: http.StatusForbidden, code: "forbidden"},
		{name: "delete by a member", method: http.MethodDelete, target: "/api/v1/admin/users/2", cookie: memberToken, status: http.StatusForbidden, code: "forbidden"},
		{name: "delete without a session", method: http.MethodDelete, target: "/api/v1/admin/users/2", status: http.StatusUnauthorized, code: "unauthenticated"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			rec := serve(router, resetRequest(tt.method, tt.target, tt.cookie, "", true))
			assertRefusedError(t, rec, tt.status, tt.code, "")
		})
	}
}

func TestAdminCancelReturnsNoContent(t *testing.T) {
	t.Parallel()
	res := &fakeResets{}
	rec := serve(resetRouter(res, newFakeLimiter(), nil),
		resetRequest(http.MethodDelete, "/api/v1/admin/users/2/password-reset", adminToken, "", true))

	if rec.Code != http.StatusNoContent {
		t.Fatalf("status = %d, want 204; body %q", rec.Code, rec.Body.String())
	}
	if res.lastCancelID != 2 {
		t.Errorf("cancel for user %d, want 2", res.lastCancelID)
	}
}

func TestAdminDeleteOutcomes(t *testing.T) {
	t.Parallel()
	tests := []struct {
		name   string
		target string
		res    *fakeResets
		status int
		code   string
	}{
		{name: "another user", target: "/api/v1/admin/users/2", res: &fakeResets{deleteOK: true}, status: http.StatusNoContent},
		{name: "the admin's own account", target: "/api/v1/admin/users/1", res: &fakeResets{}, status: http.StatusForbidden, code: "forbidden"},
		{name: "the admin account, from another admin", target: "/api/v1/admin/users/9", res: &fakeResets{deleteErr: reset.ErrAdminProtected}, status: http.StatusForbidden, code: "forbidden"},
		{name: "unknown user", target: "/api/v1/admin/users/99", res: &fakeResets{deleteErr: account.ErrUserNotFound}, status: http.StatusNotFound, code: "not_found"},
		{name: "already deleted", target: "/api/v1/admin/users/3", res: &fakeResets{deleteOK: false}, status: http.StatusNoContent},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			rec := serve(resetRouter(tt.res, newFakeLimiter(), nil),
				resetRequest(http.MethodDelete, tt.target, adminToken, "", true))
			if rec.Code != tt.status {
				t.Fatalf("status = %d, want %d; body %q", rec.Code, tt.status, rec.Body.String())
			}
			if tt.code != "" {
				assertRefusedError(t, rec, tt.status, tt.code, "")
			}
		})
	}
}

func TestAdminActionsWriteOneLogLineWithoutTheToken(t *testing.T) {
	t.Parallel()
	var buf bytes.Buffer
	logger := slog.New(slog.NewJSONHandler(&buf, &slog.HandlerOptions{Level: slog.LevelDebug}))
	router := resetRouter(&fakeResets{deleteOK: true}, newFakeLimiter(), logger)

	serve(router, resetRequest(http.MethodPost, "/api/v1/admin/users/2/password-reset", adminToken, "", true))
	serve(router, resetRequest(http.MethodDelete, "/api/v1/admin/users/2/password-reset", adminToken, "", true))
	serve(router, resetRequest(http.MethodDelete, "/api/v1/admin/users/2", adminToken, "", true))

	out := buf.String()
	for _, action := range []string{"password_reset_start", "password_reset_cancel", "delete_user"} {
		if !strings.Contains(out, `"action":"`+action+`"`) {
			t.Errorf("no log line for %s in %s", action, out)
		}
	}
	if strings.Contains(out, testResetKey) {
		t.Errorf("the reset token reached the log (REQ-031): %s", out)
	}
	if n := strings.Count(out, `"msg":"admin action"`); n != 3 {
		t.Errorf("admin action lines = %d, want one per action (3)", n)
	}
}

func TestResetRoutesRefuseOtherMethods(t *testing.T) {
	t.Parallel()
	router := resetRouter(&fakeResets{}, newFakeLimiter(), nil)
	rec := serve(router, resetRequest(http.MethodGet, resetCheckPath, "", "", true))
	if rec.Code != http.StatusMethodNotAllowed {
		t.Fatalf("GET check: status = %d, want 405", rec.Code)
	}
	if got := rec.Header().Get("Allow"); got != http.MethodPost {
		t.Errorf("Allow = %q, want POST", got)
	}
}
