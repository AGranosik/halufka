package httpapi

import (
	"log/slog"
	"net/http"
	"net/netip"
	"time"

	"github.com/AGranosik/halufka/backend/internal/account"
	"github.com/AGranosik/halufka/backend/internal/events"
	"github.com/AGranosik/halufka/backend/internal/rooms"
	"github.com/AGranosik/halufka/backend/internal/session"
)

// Deps are the router's collaborators.
type Deps struct {
	Pinger             Pinger
	Logger             *slog.Logger
	CORSAllowedOrigins []string
	// HealthTimeout bounds the database check; zero means two seconds.
	HealthTimeout time.Duration
	// Registrar, Limiter and Sessions serve POST /api/v1/auth/register. The
	// route is mounted only when all three are set.
	Registrar Registrar
	Limiter   RateLimiter
	// Sessions creates and ends sessions. Login, register and logout use it.
	Sessions Sessions
	// Credentials serves POST /api/v1/auth/login, which is mounted when
	// Limiter, Sessions and Credentials are set.
	Credentials Credentials
	// Resolver serves GET /api/v1/auth/me, and the logout route behind it,
	// which is mounted when Resolver is set.
	Resolver session.Resolver
	// AdminUsers serves GET /api/v1/admin/users and /api/v1/admin/users/{id},
	// mounted when Resolver is set too. Both sit behind RequireAdmin.
	AdminUsers account.AdminReader
	// Resets serves the password reset routes (check and complete, mounted when
	// Limiter is set too) and the admin's reset and delete actions (mounted when
	// Resolver is set too).
	Resets PasswordResets
	// TrustedProxy is the one connecting address whose X-Real-IP,
	// X-Forwarded-Proto and X-Forwarded-Host headers are believed. The zero
	// value trusts no address.
	TrustedProxy netip.Addr
	// RoomStore serves the room routes R1 to R11, mounted when Resolver is set
	// too. JoinLimiter and InvitationBaseURL must be set with it.
	RoomStore rooms.Store
	// JoinLimiter counts the failed invitation checks (REQ-R034). The app creates
	// one at start and passes the same one to every router of the process.
	JoinLimiter rooms.JoinLimiter
	// InvitationBaseURL is the base address of the invitation links (REQ-R019).
	InvitationBaseURL string
	// EventStore serves the event routes EV1 to EV10 and the points route PT1, mounted when
	// Resolver is set too.
	EventStore events.Store
}

// NewRouter builds the handler. Middleware, outermost first: request id,
// access log, CORS, recover, mux.
func NewRouter(d Deps) http.Handler {
	logger := d.Logger
	if logger == nil {
		logger = slog.New(slog.DiscardHandler)
	}
	timeout := d.HealthTimeout
	if timeout <= 0 {
		timeout = defaultHealthTimeout
	}

	mux := http.NewServeMux()
	mux.Handle("GET /api/v1/health", healthHandler(d.Pinger, timeout, logger))
	mux.HandleFunc("/api/v1/health", methodNotAllowed(http.MethodGet))
	if d.Registrar != nil && d.Limiter != nil && d.Sessions != nil {
		register := registerHandler{
			registrar: d.Registrar,
			limiter:   d.Limiter,
			sessions:  d.Sessions,
			trusted:   d.TrustedProxy,
			logger:    logger,
		}
		mux.Handle("POST "+registerPath, register)
		mux.HandleFunc(registerPath, methodNotAllowed(http.MethodPost))
	}
	mountAuth(mux, d, logger)
	mountAdmin(mux, d, logger)
	mountResets(mux, d, logger)
	mountAdminActions(mux, d, logger)
	mountRooms(mux, d, logger)
	mountEvents(mux, d, logger)
	mux.HandleFunc("/", notFound)

	return requestID(accessLog(logger, cors(d.CORSAllowedOrigins, recoverer(logger, mux))))
}

// mountAuth registers the login, logout and me routes. Login and logout pass
// the Origin check first (REQ-056). Logout and me sit behind the session guard
// (REQ-062).
func mountAuth(mux *http.ServeMux, d Deps, logger *slog.Logger) {
	if d.Limiter != nil && d.Sessions != nil && d.Credentials != nil {
		login := loginHandler{
			credentials: d.Credentials,
			sessions:    d.Sessions,
			limiter:     d.Limiter,
			trusted:     d.TrustedProxy,
			logger:      logger,
		}
		mux.Handle("POST "+loginPath, requireSameOrigin(d.TrustedProxy, login))
		mux.HandleFunc(loginPath, methodNotAllowed(http.MethodPost))
	}
	if d.Resolver == nil {
		return
	}
	guard := session.NewGuard(d.Resolver, authRefuser{logger: logger})
	mux.Handle("GET "+mePath, guard.RequireUser(meHandler{logger: logger}))
	mux.HandleFunc(mePath, methodNotAllowed(http.MethodGet))
	if d.Sessions != nil {
		logout := logoutHandler{sessions: d.Sessions, logger: logger}
		mux.Handle("POST "+logoutPath, requireSameOrigin(d.TrustedProxy, guard.RequireUser(logout)))
		mux.HandleFunc(logoutPath, methodNotAllowed(http.MethodPost))
	}
}
