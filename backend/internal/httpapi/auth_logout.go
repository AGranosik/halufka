package httpapi

import (
	"log/slog"
	"net/http"

	"github.com/AGranosik/halufka/backend/internal/session"
)

const logoutPath = "/api/v1/auth/logout"

// logoutHandler serves POST /api/v1/auth/logout. It runs behind the Origin
// check and the session guard, so a session exists. It ends that session only
// (REQ-014): another device keeps its own session (REQ-038).
type logoutHandler struct {
	sessions Sessions
	logger   *slog.Logger
}

func (h logoutHandler) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	token, ok := session.TokenFromRequest(r)
	if !ok {
		// The guard has already checked the cookie; this is only a safety net.
		writeError(w, http.StatusUnauthorized, "unauthenticated", msgUnauthenticated)
		return
	}
	if err := h.sessions.Delete(r.Context(), token); err != nil {
		failInternal(w, r, h.logger, "logout: deleting session", err)
		return
	}
	session.ClearCookie(w)
	w.WriteHeader(http.StatusNoContent)
}
