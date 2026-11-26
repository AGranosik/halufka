package httpapi

import (
	"net/http"
	"net/netip"
	"testing"

	"github.com/AGranosik/halufka/backend/internal/session"
)

// A session refused because the account changed during the login is a failed
// login like any other: the same 401, counted, and no cookie (REQ-039).
func TestLoginRefusedAtSessionCreationIsAFailedLogin(t *testing.T) {
	t.Parallel()
	sessions := newFakeSessions()
	sessions.createErr = session.ErrCredentialChanged
	lim := newFakeLimiter()

	rec := serve(loginRouter(&fakeCredentials{cred: aliceCredential(t)}, sessions, lim, netip.Addr{}),
		newLoginRequest(`{"login":"alice_01","password":"`+rightPass+`"}`))

	assertRefusedError(t, rec, http.StatusUnauthorized, "invalid_credentials", msgLoginBad)
	if lim.failures != 1 {
		t.Errorf("counted failures = %d, want 1", lim.failures)
	}
	if got := rec.Header().Values("Set-Cookie"); len(got) != 0 {
		t.Errorf("Set-Cookie = %v, want none", got)
	}
}
