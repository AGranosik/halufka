package session

import (
	"context"
	"log/slog"
	"time"
)

// Expirer removes sessions past either lifetime limit. *PostgresStore satisfies it.
type Expirer interface {
	DeleteExpired(ctx context.Context) (int64, error)
}

// Sweeper deletes expired sessions on a fixed interval. Expired sessions are
// never accepted, so sweeping only keeps the table small.
type Sweeper struct {
	expirer  Expirer
	interval time.Duration
	logger   *slog.Logger
}

// NewSweeper returns a sweeper that runs every interval. interval must be
// positive.
func NewSweeper(e Expirer, interval time.Duration, logger *slog.Logger) *Sweeper {
	return &Sweeper{expirer: e, interval: interval, logger: logger}
}

// Run sweeps once now and then on every interval, until ctx is done. A failed
// sweep is logged and the next one still runs. Run returns when ctx is done.
func (s *Sweeper) Run(ctx context.Context) {
	ticker := time.NewTicker(s.interval)
	defer ticker.Stop()
	for {
		s.sweep(ctx)
		select {
		case <-ctx.Done():
			return
		case <-ticker.C:
		}
	}
}

func (s *Sweeper) sweep(ctx context.Context) {
	removed, err := s.expirer.DeleteExpired(ctx)
	if err != nil {
		// A cancelled context is the shutdown, not a failure worth logging.
		if ctx.Err() == nil {
			s.logger.LogAttrs(ctx, slog.LevelError, "session sweep failed",
				slog.String("error", err.Error()))
		}
		return
	}
	if removed > 0 {
		s.logger.LogAttrs(ctx, slog.LevelInfo, "expired sessions removed",
			slog.Int64("removed", removed))
	}
}
