package app

import (
	"context"
	"fmt"
	"log/slog"
	"net"
	"net/http"
	"os"
	"time"

	"github.com/AGranosik/halufka/backend/internal/account"
	"github.com/AGranosik/halufka/backend/internal/config"
	"github.com/AGranosik/halufka/backend/internal/db"
	"github.com/AGranosik/halufka/backend/internal/events"
	"github.com/AGranosik/halufka/backend/internal/httpapi"
	"github.com/AGranosik/halufka/backend/internal/ratelimit"
	"github.com/AGranosik/halufka/backend/internal/reset"
	"github.com/AGranosik/halufka/backend/internal/rooms"
	"github.com/AGranosik/halufka/backend/internal/session"
)

// defaultShutdownTimeout stays under compose's stop_grace_period of 15s.
const defaultShutdownTimeout = 8 * time.Second

// sessionSweepInterval is how often expired sessions are deleted. An expired
// session is never accepted, so the sweep only keeps the table small.
const sessionSweepInterval = time.Hour

// startSweeper runs the session sweeper in its own goroutine and returns the
// function that stops it. The stop function cancels the sweeper and waits for
// it to return.
func startSweeper(ctx context.Context, e session.Expirer, logger *slog.Logger) (stop func()) {
	sweepCtx, cancel := context.WithCancel(ctx)
	done := make(chan struct{})
	sweeper := session.NewSweeper(e, sessionSweepInterval, logger)
	go func() {
		defer close(done)
		sweeper.Run(sweepCtx)
	}()
	return func() {
		cancel()
		<-done
	}
}

// Run serves the API on ln until ctx is cancelled, then drains in-flight
// requests (up to 8 s) and closes the pool. It takes ownership of ln. The
// pool is lazy, so Run starts even when the database is down.
func Run(ctx context.Context, cfg config.Config, ln net.Listener) error {
	return run(ctx, cfg, ln, NewLogger(os.Stdout, cfg.LogLevel), defaultShutdownTimeout)
}

func run(ctx context.Context, cfg config.Config, ln net.Listener, logger *slog.Logger, shutdownTimeout time.Duration) error {
	pool, err := db.NewPool(ctx, db.PoolConfig{URL: cfg.DatabaseURL, MaxConns: cfg.DBMaxConns, MinConns: cfg.DBMinConns})
	if err != nil {
		_ = ln.Close()
		return fmt.Errorf("creating database pool: %w", err)
	}
	defer pool.Close()

	// Deferred after the pool, so it runs first: no sweep is in flight when
	// the pool closes.
	sessions := session.NewPostgresStore(pool, time.Now)
	defer startSweeper(ctx, sessions, logger)()

	accounts := account.NewPostgresStore(pool)
	registrar := account.NewService(accounts)
	limiter := ratelimit.New(ratelimit.NewPostgresStore(pool), ratelimit.SystemClock{})
	// One join limit for the whole process (REQ-R034): its counts are in memory.
	joinLimiter := rooms.NewMemoryJoinLimiter(time.Now)

	srv := newServer(httpapi.NewRouter(httpapi.Deps{
		Pinger:             pool,
		Logger:             logger,
		CORSAllowedOrigins: cfg.CORSAllowedOrigins,
		Registrar:          registrar,
		Limiter:            limiter,
		Sessions:           sessions,
		Credentials:        sessions,
		Resolver:           sessions,
		AdminUsers:         accounts,
		Resets:             reset.NewService(reset.NewPostgresStore(pool)),
		TrustedProxy:       cfg.TrustedProxy,
		RoomStore:          rooms.NewPostgresStore(pool),
		JoinLimiter:        joinLimiter,
		InvitationBaseURL:  cfg.InvitationBaseURL,
		EventStore:         events.NewPostgresStore(pool),
	}), logger)

	serveErr := make(chan error, 1)
	go func() { serveErr <- srv.Serve(ln) }()
	logger.Info("listening", "addr", ln.Addr().String())

	select {
	case err := <-serveErr:
		return fmt.Errorf("serving: %w", err)
	case <-ctx.Done():
	}

	logger.Info("shutting down")
	// Not derived from ctx: that is already cancelled, and in-flight
	// requests get the full window.
	sctx, cancel := context.WithTimeout(context.Background(), shutdownTimeout)
	defer cancel()
	err = srv.Shutdown(sctx)
	if err != nil {
		_ = srv.Close() // force-close what did not drain
	}
	// Serve returns http.ErrServerClosed once Shutdown has begun.
	logger.Debug("server stopped", "serve_error", <-serveErr)
	if err != nil {
		return fmt.Errorf("shutting down: %w", err)
	}
	return nil
}

// newServer applies the timeouts. BaseContext is deliberately left alone:
// requests must outlive the shutdown signal until they drain.
func newServer(h http.Handler, logger *slog.Logger) *http.Server {
	return &http.Server{
		Handler:           h,
		ReadHeaderTimeout: 5 * time.Second,
		ReadTimeout:       10 * time.Second,
		WriteTimeout:      15 * time.Second,
		IdleTimeout:       60 * time.Second,
		ErrorLog:          slog.NewLogLogger(logger.Handler(), slog.LevelError),
	}
}
