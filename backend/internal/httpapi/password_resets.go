package httpapi

import (
	"context"
	"encoding/json"
	"errors"
	"io"
	"log/slog"
	"net/http"
	"net/netip"
	"strconv"
	"time"

	"github.com/AGranosik/halufka/backend/internal/account"
	"github.com/AGranosik/halufka/backend/internal/ratelimit"
	"github.com/AGranosik/halufka/backend/internal/reset"
	"github.com/AGranosik/halufka/backend/internal/session"
)

const (
	resetCheckPath    = "/api/v1/password-resets/check"
	resetCompletePath = "/api/v1/password-resets/complete"
	adminResetPath    = "/api/v1/admin/users/{id}/password-reset"
	adminDeletePath   = "/api/v1/admin/users/{id}"

	// The page the reset link opens. The token follows '#', so it never reaches the server.
	resetPagePath = "/reset"

	// maxResetBody caps the reset bodies. A valid one is far smaller.
	maxResetBody = 4 << 10
)

// Messages of the reset routes. Placeholders until the UI copy of E2 is wired
// in the frontend step; the texts below are the E2 copy.
const (
	msgLinkInvalid    = "This link is not valid."
	msgCharacterRule  = "Use 8 to 128 characters with no spaces."
	msgSamePassword   = "Choose a password different from your current one."
	msgSelfDelete     = "You cannot delete your own account."
	msgAdminProtected = "This account cannot be deleted."
)

// PasswordResets serves the reset routes and the admin's reset and delete
// actions. *reset.Service satisfies it.
type PasswordResets interface {
	StartReset(ctx context.Context, userID int64) (string, error)
	CancelReset(ctx context.Context, userID int64) error
	DeleteUser(ctx context.Context, actorID, targetID int64) (bool, error)
	Check(ctx context.Context, token, login, name, surname string) error
	Complete(ctx context.Context, token, login, name, surname, password string) error
}

// resetBody is the JSON body of the check and complete routes. The token is in
// the body, never in the path (REQ-046, the reset page reads it from the fragment).
type resetBody struct {
	Token    string `json:"token"`
	Login    string `json:"login"`
	Name     string `json:"name"`
	Surname  string `json:"surname"`
	Password string `json:"password"`
}

// decodeResetBody reads one JSON object. Unknown fields, trailing data and a
// body over maxResetBody are errors.
func decodeResetBody(w http.ResponseWriter, r *http.Request) (resetBody, error) {
	var in resetBody
	dec := json.NewDecoder(http.MaxBytesReader(w, r.Body, maxResetBody))
	dec.DisallowUnknownFields()
	if err := dec.Decode(&in); err != nil {
		return resetBody{}, err
	}
	if err := dec.Decode(&struct{}{}); !errors.Is(err, io.EOF) {
		return resetBody{}, errors.New("decoding reset body: trailing data")
	}
	return in, nil
}

// resetCheckHandler serves POST /api/v1/password-resets/check (REQ-022, REQ-024).
// It counts an identity mismatch as a failed attempt (REQ-027).
type resetCheckHandler struct {
	resets  PasswordResets
	limiter RateLimiter
	trusted netip.Addr
	logger  *slog.Logger
}

func (h resetCheckHandler) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	ip := clientIP(r, h.trusted)
	if !allowResetAttempt(w, r, h.limiter, h.logger, ratelimit.ResetCheck, ip) {
		return
	}
	in, err := decodeResetBody(w, r)
	if err != nil {
		refuseReset(w, r, h.limiter, h.logger, ratelimit.ResetCheck, ip)
		return
	}
	err = h.resets.Check(r.Context(), in.Token, in.Login, in.Name, in.Surname)
	switch {
	case errors.Is(err, reset.ErrLinkInvalid):
		writeError(w, http.StatusNotFound, "not_found", msgLinkInvalid)
	case errors.Is(err, reset.ErrIdentityMismatch):
		refuseReset(w, r, h.limiter, h.logger, ratelimit.ResetCheck, ip)
	case err != nil:
		failInternal(w, r, h.logger, "reset: checking", err)
	default:
		w.WriteHeader(http.StatusNoContent)
	}
}

// resetCompleteHandler serves POST /api/v1/password-resets/complete (REQ-023).
// The identity is checked again (REQ-022). A mismatch counts as a failed attempt
// on the complete endpoint; a password that breaks the rules does not count.
type resetCompleteHandler struct {
	resets  PasswordResets
	limiter RateLimiter
	trusted netip.Addr
	logger  *slog.Logger
}

func (h resetCompleteHandler) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	ip := clientIP(r, h.trusted)
	if !allowResetAttempt(w, r, h.limiter, h.logger, ratelimit.ResetComplete, ip) {
		return
	}
	in, err := decodeResetBody(w, r)
	if err != nil {
		refuseReset(w, r, h.limiter, h.logger, ratelimit.ResetComplete, ip)
		return
	}
	err = h.resets.Complete(r.Context(), in.Token, in.Login, in.Name, in.Surname, in.Password)
	var verr account.ValidationError
	switch {
	case errors.Is(err, reset.ErrLinkInvalid):
		writeError(w, http.StatusNotFound, "not_found", msgLinkInvalid)
	case errors.Is(err, reset.ErrIdentityMismatch):
		refuseReset(w, r, h.limiter, h.logger, ratelimit.ResetComplete, ip)
	case errors.Is(err, reset.ErrSamePassword):
		writeError(w, http.StatusBadRequest, "validation_failed", msgSamePassword)
	case errors.As(err, &verr):
		writeError(w, http.StatusBadRequest, "validation_failed", msgCharacterRule)
	case err != nil:
		failInternal(w, r, h.logger, "reset: completing", err)
	default:
		w.WriteHeader(http.StatusNoContent)
	}
}

// allowResetAttempt applies the rate limit of one endpoint. It writes the 429
// and returns false when the client is over the limit, or the 500 on a store error.
func allowResetAttempt(w http.ResponseWriter, r *http.Request, limiter RateLimiter, logger *slog.Logger, endpoint ratelimit.Endpoint, ip netip.Addr) bool {
	allowed, retryAfter, err := limiter.Check(r.Context(), endpoint, ip)
	if err != nil {
		failInternal(w, r, logger, "reset: checking rate limit", err)
		return false
	}
	if !allowed {
		w.Header().Set("Retry-After", strconv.FormatInt(int64(retryAfter/time.Second), 10))
		writeError(w, http.StatusTooManyRequests, "rate_limited", msgTooMany)
		return false
	}
	return true
}

// refuseReset counts a failed attempt and writes the generic mismatch refusal (REQ-039, REQ-024).
func refuseReset(w http.ResponseWriter, r *http.Request, limiter RateLimiter, logger *slog.Logger, endpoint ratelimit.Endpoint, ip netip.Addr) {
	if err := limiter.RecordFailure(r.Context(), endpoint, ip); err != nil {
		logger.LogAttrs(r.Context(), slog.LevelError, "reset: recording failed attempt",
			slog.String("request_id", requestIDFrom(r.Context())),
			slog.String("error", err.Error()),
		)
	}
	writeError(w, http.StatusUnauthorized, "invalid_credentials", msgLoginFailed)
}

// startResetHandler serves POST /api/v1/admin/users/{id}/password-reset (REQ-021).
// The response carries the one-time link, with the token after '#'. The link is
// never logged and is sent with no-store.
type startResetHandler struct {
	resets  PasswordResets
	trusted netip.Addr
	logger  *slog.Logger
}

type resetLinkBody struct {
	ResetLink string `json:"resetLink"`
}

func (h startResetHandler) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	id, ok := parseUserID(r.PathValue("id"))
	if !ok {
		writeError(w, http.StatusNotFound, "not_found", msgUserNotFound)
		return
	}
	token, err := h.resets.StartReset(r.Context(), id)
	if errors.Is(err, account.ErrUserNotFound) {
		writeError(w, http.StatusNotFound, "not_found", msgUserNotFound)
		return
	}
	if err != nil {
		failInternal(w, r, h.logger, "admin: starting reset", err)
		return
	}
	origin := requestOrigin(r, h.trusted)
	if origin == "" {
		failInternal(w, r, h.logger, "admin: starting reset", errors.New("request origin unknown"))
		return
	}
	logAdminAction(h.logger, r, "password_reset_start", id)
	w.Header().Set("Cache-Control", "no-store")
	writeJSON(w, http.StatusOK, resetLinkBody{ResetLink: origin + resetPagePath + "#" + token})
}

// cancelResetHandler serves DELETE /api/v1/admin/users/{id}/password-reset (REQ-047).
type cancelResetHandler struct {
	resets PasswordResets
	logger *slog.Logger
}

func (h cancelResetHandler) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	id, ok := parseUserID(r.PathValue("id"))
	if !ok {
		writeError(w, http.StatusNotFound, "not_found", msgUserNotFound)
		return
	}
	if err := h.resets.CancelReset(r.Context(), id); err != nil {
		failInternal(w, r, h.logger, "admin: cancelling reset", err)
		return
	}
	logAdminAction(h.logger, r, "password_reset_cancel", id)
	w.WriteHeader(http.StatusNoContent)
}

// deleteUserHandler serves DELETE /api/v1/admin/users/{id} (REQ-020). A user
// already deleted is 204 with nothing changed (REQ-045).
type deleteUserHandler struct {
	resets PasswordResets
	logger *slog.Logger
}

func (h deleteUserHandler) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	id, ok := parseUserID(r.PathValue("id"))
	if !ok {
		writeError(w, http.StatusNotFound, "not_found", msgUserNotFound)
		return
	}
	actor, ok := session.UserFrom(r.Context())
	if !ok {
		failInternal(w, r, h.logger, "admin: deleting user", errors.New("session guard set no user"))
		return
	}
	changed, err := h.resets.DeleteUser(r.Context(), actor.ID, id)
	switch {
	case errors.Is(err, reset.ErrSelfDelete):
		writeError(w, http.StatusForbidden, "forbidden", msgSelfDelete)
		return
	case errors.Is(err, reset.ErrAdminProtected):
		writeError(w, http.StatusForbidden, "forbidden", msgAdminProtected)
		return
	case errors.Is(err, account.ErrUserNotFound):
		writeError(w, http.StatusNotFound, "not_found", msgUserNotFound)
		return
	case err != nil:
		failInternal(w, r, h.logger, "admin: deleting user", err)
		return
	}
	logAdminActionChanged(h.logger, r, "delete_user", id, changed)
	w.WriteHeader(http.StatusNoContent)
}

// logAdminAction writes the one structured line of an admin action (REQ-031).
// It names who did what to whom; it never carries a token or a password.
func logAdminAction(logger *slog.Logger, r *http.Request, action string, targetID int64) {
	logAdminActionChanged(logger, r, action, targetID, true)
}

func logAdminActionChanged(logger *slog.Logger, r *http.Request, action string, targetID int64, changed bool) {
	actorID := int64(0)
	if actor, ok := session.UserFrom(r.Context()); ok {
		actorID = actor.ID
	}
	logger.LogAttrs(r.Context(), slog.LevelInfo, "admin action",
		slog.String("request_id", requestIDFrom(r.Context())),
		slog.String("action", action),
		slog.Int64("admin_id", actorID),
		slog.Int64("user_id", targetID),
		slog.Bool("changed", changed),
	)
}

// mountResets registers the public reset routes. Both pass the Origin check,
// then the rate limit (REQ-027, REQ-056).
func mountResets(mux *http.ServeMux, d Deps, logger *slog.Logger) {
	if d.Resets == nil || d.Limiter == nil {
		return
	}
	check := resetCheckHandler{resets: d.Resets, limiter: d.Limiter, trusted: d.TrustedProxy, logger: logger}
	complete := resetCompleteHandler{resets: d.Resets, limiter: d.Limiter, trusted: d.TrustedProxy, logger: logger}
	mux.Handle("POST "+resetCheckPath, requireSameOrigin(d.TrustedProxy, check))
	mux.HandleFunc(resetCheckPath, methodNotAllowed(http.MethodPost))
	mux.Handle("POST "+resetCompletePath, requireSameOrigin(d.TrustedProxy, complete))
	mux.HandleFunc(resetCompletePath, methodNotAllowed(http.MethodPost))
}

// mountAdminActions registers the admin's reset and delete routes. Each one
// passes the Origin check, then RequireAdmin (REQ-041, REQ-056).
func mountAdminActions(mux *http.ServeMux, d Deps, logger *slog.Logger) {
	if d.Resolver == nil || d.Resets == nil {
		return
	}
	guard := session.NewGuard(d.Resolver, authRefuser{logger: logger})
	start := startResetHandler{resets: d.Resets, trusted: d.TrustedProxy, logger: logger}
	cancel := cancelResetHandler{resets: d.Resets, logger: logger}
	del := deleteUserHandler{resets: d.Resets, logger: logger}

	mux.Handle("POST "+adminResetPath, requireSameOrigin(d.TrustedProxy, guard.RequireAdmin(start)))
	mux.Handle("DELETE "+adminResetPath, requireSameOrigin(d.TrustedProxy, guard.RequireAdmin(cancel)))
	mux.HandleFunc(adminResetPath, methodNotAllowed("POST, DELETE"))
	mux.Handle("DELETE "+adminDeletePath, requireSameOrigin(d.TrustedProxy, guard.RequireAdmin(del)))
}
