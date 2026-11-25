package session

import (
	"context"
	"errors"
	"net/http"
)

// Resolver finds the user behind a session token. *PostgresStore satisfies it.
type Resolver interface {
	Resolve(ctx context.Context, token string) (User, error)
}

// Refuser writes the response for a request the guard refuses. The response
// body is the caller's to define; httpapi writes the JSON envelope.
type Refuser interface {
	// Unauthenticated: no valid session (401).
	Unauthenticated(w http.ResponseWriter, r *http.Request)
	// Forbidden: a valid session without the needed role (403).
	Forbidden(w http.ResponseWriter, r *http.Request)
	// Failed: the session could not be checked (500).
	Failed(w http.ResponseWriter, r *http.Request, err error)
}

// Guard refuses requests that do not carry a valid session.
type Guard struct {
	resolver Resolver
	refuser  Refuser
}

// NewGuard returns a guard that checks sessions with resolver and answers
// refusals with refuser.
func NewGuard(resolver Resolver, refuser Refuser) Guard {
	return Guard{resolver: resolver, refuser: refuser}
}

type userKey struct{}

// UserFrom returns the user that a guard placed in ctx.
func UserFrom(ctx context.Context) (User, bool) {
	u, ok := ctx.Value(userKey{}).(User)
	return u, ok
}

// RequireUser passes the request on when it carries a valid session, with the
// user in its context. Otherwise it refuses the request.
func (g Guard) RequireUser(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		u, ok := g.user(w, r)
		if !ok {
			return
		}
		next.ServeHTTP(w, r.WithContext(context.WithValue(r.Context(), userKey{}, u)))
	})
}

// RequireAdmin is RequireUser for the admin account only (REQ-041): a request
// without a session is 401, and one from a logged-in non-admin is 403.
func (g Guard) RequireAdmin(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		u, ok := g.user(w, r)
		if !ok {
			return
		}
		if !u.IsAdmin {
			g.refuser.Forbidden(w, r)
			return
		}
		next.ServeHTTP(w, r.WithContext(context.WithValue(r.Context(), userKey{}, u)))
	})
}

// user resolves the request's session. When it returns false, the refusal has
// already been written.
func (g Guard) user(w http.ResponseWriter, r *http.Request) (User, bool) {
	token, ok := TokenFromRequest(r)
	if !ok {
		g.refuser.Unauthenticated(w, r)
		return User{}, false
	}
	u, err := g.resolver.Resolve(r.Context(), token)
	switch {
	case errors.Is(err, ErrNoSession):
		g.refuser.Unauthenticated(w, r)
		return User{}, false
	case err != nil:
		g.refuser.Failed(w, r, err)
		return User{}, false
	}
	return u, true
}
