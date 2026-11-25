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

	"github.com/AGranosik/halufka/backend/internal/account"
	"github.com/AGranosik/halufka/backend/internal/ratelimit"
	"github.com/AGranosik/halufka/backend/internal/session"
)

const (
	registerPath = "/api/v1/auth/register"
	// maxRegisterBody caps the registration body. A valid one is far smaller.
	maxRegisterBody = 4 << 10
)

// Messages and codes of the registration endpoint. The validation text is a
// placeholder until the UI design step fixes the final copy.
const (
	msgRegisterValidation = "Check the entered details."
	msgRegisterOrigin     = "This request was refused."
	msgRegisterRateLimit  = "Too many attempts. Try again later."
	msgLoginTaken         = "This login is already taken"
	msgNameTaken          = "This name and surname are already registered"
)

// Registrar creates accounts. *account.Service satisfies it.
type Registrar interface {
	Register(ctx context.Context, in account.Registration) (account.User, error)
}

// RateLimiter refuses attempts over the failure limit and counts failures.
// *ratelimit.Limiter satisfies it.
type RateLimiter interface {
	Check(ctx context.Context, endpoint ratelimit.Endpoint, ip netip.Addr) (allowed bool, retryAfter time.Duration, err error)
	RecordFailure(ctx context.Context, endpoint ratelimit.Endpoint, ip netip.Addr) error
}

// registerHandler serves POST /api/v1/auth/register. It refuses a request
// from a foreign origin, then applies the rate limit, then decodes the body
// and creates the account.
//
// Refused and malformed requests that reach the limit count as failed
// attempts: validation errors (400) and duplicates (409). Origin refusals and
// rate-limited requests do not count.
type registerHandler struct {
	registrar Registrar
	limiter   RateLimiter
	sessions  Sessions
	trusted   netip.Addr
	logger    *slog.Logger
}

type registeredUser struct {
	ID      int64  `json:"id"`
	Login   string `json:"login"`
	Name    string `json:"name"`
	Surname string `json:"surname"`
	IsAdmin bool   `json:"isAdmin"`
}

type registerResponse struct {
	User registeredUser `json:"user"`
}

func (h registerHandler) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	if !sameOrigin(r, h.trusted, r.Header.Get("Origin")) {
		writeError(w, http.StatusForbidden, "origin_forbidden", msgRegisterOrigin)
		return
	}

	ip := clientIP(r, h.trusted)
	allowed, retryAfter, err := h.limiter.Check(r.Context(), ratelimit.Register, ip)
	if err != nil {
		h.internalError(w, r, err)
		return
	}
	if !allowed {
		w.Header().Set("Retry-After", strconv.FormatInt(int64(retryAfter/time.Second), 10))
		writeError(w, http.StatusTooManyRequests, "rate_limited", msgRegisterRateLimit)
		return
	}

	in, err := decodeRegistration(w, r)
	if err != nil {
		h.validationFailed(w, r, ip)
		return
	}
	user, err := h.registrar.Register(r.Context(), in)
	if err != nil {
		h.registrationFailed(w, r, ip, err)
		return
	}
	// A new account is logged in at once (REQ-036).
	token, err := h.sessions.Create(r.Context(), user.ID)
	if err != nil {
		h.internalError(w, r, err)
		return
	}
	session.SetCookie(w, token)
	writeJSON(w, http.StatusCreated, registerResponse{User: registeredUser{
		ID:      user.ID,
		Login:   user.Login,
		Name:    user.Name,
		Surname: user.Surname,
		IsAdmin: user.IsAdmin,
	}})
}

// registrationFailed answers a registration the service refused.
func (h registerHandler) registrationFailed(w http.ResponseWriter, r *http.Request, ip netip.Addr, err error) {
	var ve account.ValidationError
	switch {
	case errors.As(err, &ve):
		h.validationFailed(w, r, ip)
	case errors.Is(err, account.ErrLoginTaken):
		h.duplicateFailed(w, r, ip, "login_taken", msgLoginTaken)
	case errors.Is(err, account.ErrNameTaken):
		h.duplicateFailed(w, r, ip, "name_taken", msgNameTaken)
	default:
		h.internalError(w, r, err)
	}
}

func (h registerHandler) validationFailed(w http.ResponseWriter, r *http.Request, ip netip.Addr) {
	h.countFailure(r, ip)
	writeError(w, http.StatusBadRequest, "validation_failed", msgRegisterValidation)
}

func (h registerHandler) duplicateFailed(w http.ResponseWriter, r *http.Request, ip netip.Addr, code, message string) {
	h.countFailure(r, ip)
	writeError(w, http.StatusConflict, code, message)
}

// countFailure records one failed attempt. A counting error is logged and the
// client still gets its answer: the attempt was refused either way.
func (h registerHandler) countFailure(r *http.Request, ip netip.Addr) {
	if err := h.limiter.RecordFailure(r.Context(), ratelimit.Register, ip); err != nil {
		h.logger.LogAttrs(r.Context(), slog.LevelError, "register: recording failed attempt",
			slog.String("request_id", requestIDFrom(r.Context())),
			slog.String("error", err.Error()),
		)
	}
}

func (h registerHandler) internalError(w http.ResponseWriter, r *http.Request, err error) {
	h.logger.LogAttrs(r.Context(), slog.LevelError, "register: internal error",
		slog.String("request_id", requestIDFrom(r.Context())),
		slog.String("error", err.Error()),
	)
	writeError(w, http.StatusInternalServerError, "internal", "internal error")
}

// decodeRegistration reads exactly one JSON object with the four registration
// fields. Unknown fields, trailing data and a body over maxRegisterBody are
// errors. The Content-Type header is not checked.
func decodeRegistration(w http.ResponseWriter, r *http.Request) (account.Registration, error) {
	var body struct {
		Login    string `json:"login"`
		Password string `json:"password"`
		Name     string `json:"name"`
		Surname  string `json:"surname"`
	}
	dec := json.NewDecoder(http.MaxBytesReader(w, r.Body, maxRegisterBody))
	dec.DisallowUnknownFields()
	if err := dec.Decode(&body); err != nil {
		return account.Registration{}, fmt.Errorf("decoding registration: %w", err)
	}
	if err := dec.Decode(&struct{}{}); !errors.Is(err, io.EOF) {
		return account.Registration{}, errors.New("decoding registration: trailing data")
	}
	return account.Registration{
		Login:    body.Login,
		Password: body.Password,
		Name:     body.Name,
		Surname:  body.Surname,
	}, nil
}
