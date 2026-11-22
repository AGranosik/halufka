package httpapi

import (
	"log/slog"
	"net/http"
	"time"
)

// Deps are the router's collaborators.
type Deps struct {
	Pinger             Pinger
	Logger             *slog.Logger
	CORSAllowedOrigins []string
	// HealthTimeout bounds the database check; zero means two seconds.
	HealthTimeout time.Duration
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
	mux.HandleFunc("/", notFound)

	return requestID(accessLog(logger, cors(d.CORSAllowedOrigins, recoverer(logger, mux))))
}
