package app

import (
	"context"
	"errors"
	"fmt"
	"io"
	"time"

	"github.com/AGranosik/halufka/backend/internal/config"
	"github.com/AGranosik/halufka/backend/internal/db"
)

// ErrUsage marks a command line the program does not accept.
var ErrUsage = errors.New("usage error")

// MigrateCmd is a migrate subcommand.
type MigrateCmd string

// Migrate subcommands. There is deliberately no down: migrations are forward-only.
const (
	MigrateUp     MigrateCmd = "up"
	MigrateStatus MigrateCmd = "status"
)

// ParseMigrateArgs validates the arguments after "migrate". It is pure so
// main can reject a bad command before loading any configuration.
func ParseMigrateArgs(args []string) (MigrateCmd, error) {
	if len(args) != 1 {
		return "", fmt.Errorf("%w: migrate takes exactly one of: up, status", ErrUsage)
	}
	switch cmd := MigrateCmd(args[0]); cmd {
	case MigrateUp, MigrateStatus:
		return cmd, nil
	}
	return "", fmt.Errorf("%w: unknown migrate command %q (want up or status)", ErrUsage, args[0])
}

// Migrate runs cmd against cfg.DatabaseURL and reports to out.
func Migrate(ctx context.Context, cfg config.Config, cmd MigrateCmd, out io.Writer) error {
	pool, err := db.NewPool(ctx, db.PoolConfig{URL: cfg.DatabaseURL, MaxConns: cfg.DBMaxConns, MinConns: cfg.DBMinConns})
	if err != nil {
		return fmt.Errorf("creating database pool: %w", err)
	}
	defer pool.Close()

	m, err := db.NewMigrator(pool)
	if err != nil {
		return fmt.Errorf("creating migrator: %w", err)
	}
	defer func() { _ = m.Close() }()

	switch cmd {
	case MigrateUp:
		return migrateUp(ctx, m, out)
	case MigrateStatus:
		return migrateStatus(ctx, m, out)
	}
	return fmt.Errorf("%w: unknown migrate command %q", ErrUsage, cmd)
}

func migrateUp(ctx context.Context, m *db.Migrator, out io.Writer) error {
	res, err := m.Up(ctx)
	for _, r := range res {
		_, _ = fmt.Fprintf(out, "applied %s (version %d)\n", r.Name, r.Version)
	}
	if err != nil {
		return err
	}
	if len(res) == 0 {
		_, _ = fmt.Fprintln(out, "no pending migrations")
	}
	return nil
}

func migrateStatus(ctx context.Context, m *db.Migrator, out io.Writer) error {
	st, err := m.Status(ctx)
	if err != nil {
		return err
	}
	for _, s := range st {
		state := "pending"
		if s.Applied {
			state = "applied " + s.AppliedAt.UTC().Format(time.RFC3339)
		}
		_, _ = fmt.Fprintf(out, "%s %s\n", s.Name, state)
	}
	return nil
}
