package httpapi

import (
	"errors"
	"log/slog"
	"net/http"

	"github.com/AGranosik/halufka/backend/internal/session"
)

const mePath = "/api/v1/auth/me"

// Messages of the session guard's refusals. Placeholders until the UI design
// step fixes the copy.
const (
	msgUnauthenticated = "You are not logged in."
	msgForbidden       = "You do not have access to this page."
)

// meHandler serves GET /api/v1/auth/me. It runs behind the session guard, which
// puts the user in the request context.
type meHandler struct {
	logger *slog.Logger
}

func (h meHandler) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	u, ok := session.UserFrom(r.Context())
	if !ok {
		failInternal(w, r, h.logger, "me: no user in context", errors.New("session guard set no user"))
		return
	}
	writeJSON(w, http.StatusOK, authResponse{User: authUserBody(u)})
}

// authRefuser writes the JSON envelope for the session guard's refusals.
type authRefuser struct {
	logger *slog.Logger
}

func (a authRefuser) Unauthenticated(w http.ResponseWriter, _ *http.Request) {
	writeError(w, http.StatusUnauthorized, "unauthenticated", msgUnauthenticated)
}

func (a authRefuser) Forbidden(w http.ResponseWriter, _ *http.Request) {
	writeError(w, http.StatusForbidden, "forbidden", msgForbidden)
}

func (a authRefuser) Failed(w http.ResponseWriter, r *http.Request, err error) {
	failInternal(w, r, a.logger, "session check failed", err)
}
