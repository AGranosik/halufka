package httpapi

import (
	"context"
	"log/slog"
	"net/http"
	"time"
)

// defaultHealthTimeout bounds the database round trip of one health request.
const defaultHealthTimeout = 2 * time.Second

// Pinger checks that the database is reachable. *pgxpool.Pool satisfies it.
type Pinger interface {
	Ping(ctx context.Context) error
}

type healthResponse struct {
	Status string `json:"status"`
	DB     string `json:"db"`
}

func healthHandler(p Pinger, timeout time.Duration, logger *slog.Logger) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		ctx, cancel := context.WithTimeout(r.Context(), timeout)
		defer cancel()
		err := p.Ping(ctx)

		// A client that went away is neither healthy nor unhealthy: write
		// nothing, the access log records 499.
		if r.Context().Err() != nil {
			return
		}
		if err != nil {
			logger.LogAttrs(r.Context(), slog.LevelWarn, "health: database ping failed",
				slog.String("request_id", requestIDFrom(r.Context())),
				slog.String("error", err.Error()),
			)
			w.Header().Set("Retry-After", "2")
			writeError(w, http.StatusServiceUnavailable, "db_unavailable", "database unavailable")
			return
		}
		writeJSON(w, http.StatusOK, healthResponse{Status: "ok", DB: "ok"})
	}
}
