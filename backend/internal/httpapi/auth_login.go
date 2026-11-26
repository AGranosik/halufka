package httpapi

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"log/slog"
	"net/http"
	"net/netip"
	"strconv"
	"time"

	"github.com/AGranosik/halufka/backend/internal/password"
	"github.com/AGranosik/halufka/backend/internal/ratelimit"
	"github.com/AGranosik/halufka/backend/internal/session"
)

const (
	loginPath = "/api/v1/auth/login"
	// maxLoginBody caps the login body. A valid one is far smaller.
	maxLoginBody = 4 << 10
)

// Messages of the auth routes. The texts are placeholders until the UI design
// step fixes the final copy, except the failed-login text, which is approved
// (REQ-039).
const (
	msgLoginFailed   = "The details you entered do not match."
	msgTooMany       = "Too many attempts. Try again later."
	msgOriginRefused = "This request was refused."
)

// dummyHash is a well-formed Argon2id encoding of a random string. A login
// that names no account is checked against it, so it costs the same time as
// a login that names one (REQ-039). It belongs to no account.
const dummyHash = "$argon2id$v=19$m=19456,t=2,p=1$U84iW2jnC/qWyBvK9DZI3A$JCo422OeGAy76FBNGSp171v6D7869ClvupWitsxLGzI"

// errBadCredentials is the one outcome of a login that the visitor caused:
// an unknown login, a wrong password, a deleted account, or an open reset.
var errBadCredentials = errors.New("login: details do not match")

// Sessions creates and ends login sessions. *session.PostgresStore satisfies it.
type Sessions interface {
	Create(ctx context.Context, userID int64) (string, error)
	// CreateForLogin starts a session only while verifiedHash still logs the
	// user in, and returns session.ErrCredentialChanged otherwise.
	CreateForLogin(ctx context.Context, userID int64, verifiedHash string) (string, error)
	Delete(ctx context.Context, token string) error
}

// Credentials finds the account that a login names. *session.PostgresStore satisfies it.
type Credentials interface {
	CredentialByLogin(ctx context.Context, login string) (session.Credential, error)
}

// authResponse is the body of the login, register and me responses.
type authResponse struct {
	User registeredUser `json:"user"`
}

// authUserBody is the user as the auth responses show it. It has the same
// fields as the registration response, so the two cannot drift apart.
func authUserBody(u session.User) registeredUser {
	return registeredUser{
		ID:      u.ID,
		Login:   u.Login,
		Name:    u.Name,
		Surname: u.Surname,
		IsAdmin: u.IsAdmin,
	}
}

// loginRequest is the login body (REQ-013).
type loginRequest struct {
	Login    string `json:"login"`
	Password string `json:"password"`
}

// loginHandler serves POST /api/v1/auth/login. The Origin check runs before it
// (requireSameOrigin). It then applies the rate limit, decodes the body, checks
// the credentials, and starts a session.
//
// Every failed attempt is counted, and all of them get the same 401 body. A
// success is not counted, and a refused attempt is not counted either.
type loginHandler struct {
	credentials Credentials
	sessions    Sessions
	limiter     RateLimiter
	trusted     netip.Addr
	logger      *slog.Logger
}

func (h loginHandler) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	ip := clientIP(r, h.trusted)
	allowed, retryAfter, err := h.limiter.Check(r.Context(), ratelimit.Login, ip)
	if err != nil {
		failInternal(w, r, h.logger, "login: checking rate limit", err)
		return
	}
	if !allowed {
		w.Header().Set("Retry-After", strconv.FormatInt(int64(retryAfter/time.Second), 10))
		writeError(w, http.StatusTooManyRequests, "rate_limited", msgTooMany)
		return
	}

	in, err := decodeLogin(w, r)
	if err != nil {
		h.refuse(w, r, ip)
		return
	}
	c, err := h.authenticate(r.Context(), in)
	switch {
	case errors.Is(err, errBadCredentials):
		h.refuse(w, r, ip)
		return
	case err != nil:
		failInternal(w, r, h.logger, "login: checking credentials", err)
		return
	}

	// A reset or a delete may have committed while the password was verified.
	token, err := h.sessions.CreateForLogin(r.Context(), c.User.ID, c.PasswordHash)
	switch {
	case errors.Is(err, session.ErrCredentialChanged):
		h.refuse(w, r, ip)
		return
	case err != nil:
		failInternal(w, r, h.logger, "login: creating session", err)
		return
	}
	session.SetCookie(w, token)
	writeJSON(w, http.StatusOK, authResponse{User: authUserBody(c.User)})
}

// authenticate returns the credential of the active account that in names, with
// the password in in. Every mismatch, including a deleted account, is errBadCredentials. Any
// other error is a server fault.
func (h loginHandler) authenticate(ctx context.Context, in loginRequest) (session.Credential, error) {
	c, err := h.credentials.CredentialByLogin(ctx, in.Login)
	if errors.Is(err, session.ErrUnknownLogin) {
		// The result is ignored on purpose: the work is what hides the login.
		_, _ = password.Verify(in.Password, dummyHash)
		return session.Credential{}, errBadCredentials
	}
	if err != nil {
		return session.Credential{}, fmt.Errorf("looking up login: %w", err)
	}
	ok, err := password.Verify(in.Password, c.PasswordHash)
	if err != nil {
		return session.Credential{}, fmt.Errorf("verifying password: %w", err)
	}
	if !ok || !c.Active {
		return session.Credential{}, errBadCredentials
	}
	return c, nil
}

// refuse counts one failed attempt and answers with the one 401 body (REQ-039).
// A counting error is logged; the visitor gets the same answer either way.
func (h loginHandler) refuse(w http.ResponseWriter, r *http.Request, ip netip.Addr) {
	if err := h.limiter.RecordFailure(r.Context(), ratelimit.Login, ip); err != nil {
		h.logger.LogAttrs(r.Context(), slog.LevelError, "login: recording failed attempt",
			slog.String("request_id", requestIDFrom(r.Context())),
			slog.String("error", err.Error()),
		)
	}
	writeError(w, http.StatusUnauthorized, "invalid_credentials", msgLoginFailed)
}

// decodeLogin reads exactly one JSON object with the login fields. Unknown
// fields, trailing data and a body over maxLoginBody are errors. The
// Content-Type header is not checked.
func decodeLogin(w http.ResponseWriter, r *http.Request) (loginRequest, error) {
	var in loginRequest
	dec := json.NewDecoder(http.MaxBytesReader(w, r.Body, maxLoginBody))
	dec.DisallowUnknownFields()
	if err := dec.Decode(&in); err != nil {
		return loginRequest{}, fmt.Errorf("decoding login: %w", err)
	}
	if err := dec.Decode(&struct{}{}); !errors.Is(err, io.EOF) {
		return loginRequest{}, errors.New("decoding login: trailing data")
	}
	return in, nil
}

// requireSameOrigin refuses a request whose Origin is not the request's own
// origin, with 403 (REQ-056). It runs before the handler it wraps, so a refused
// request is not counted and learns nothing about the session.
func requireSameOrigin(trusted netip.Addr, next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if !sameOrigin(r, trusted, r.Header.Get("Origin")) {
			writeError(w, http.StatusForbidden, "origin_forbidden", msgOriginRefused)
			return
		}
		next.ServeHTTP(w, r)
	})
}

// failInternal logs err under what and answers with the generic 500 envelope.
// The client never sees the error text.
func failInternal(w http.ResponseWriter, r *http.Request, logger *slog.Logger, what string, err error) {
	logger.LogAttrs(r.Context(), slog.LevelError, what,
		slog.String("request_id", requestIDFrom(r.Context())),
		slog.String("error", err.Error()),
	)
	writeError(w, http.StatusInternalServerError, "internal", "internal error")
}
