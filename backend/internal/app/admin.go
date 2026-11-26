package app

import (
	"context"
	"fmt"
	"io"

	"github.com/AGranosik/halufka/backend/internal/account"
	"github.com/AGranosik/halufka/backend/internal/adminscript"
	"github.com/AGranosik/halufka/backend/internal/config"
	"github.com/AGranosik/halufka/backend/internal/db"
	"github.com/AGranosik/halufka/backend/internal/reset"
)

// AdminCmd is an admin subcommand.
type AdminCmd string

// Admin subcommands (REQ-015). reset is what the spec calls the --reset mode.
const (
	AdminCreate AdminCmd = "create"
	AdminReset  AdminCmd = "reset"
)

// ParseAdminArgs validates the arguments after "admin". Like ParseMigrateArgs
// it is pure. Extra arguments are not repeated in the error: someone may have
// typed a password there.
func ParseAdminArgs(args []string) (AdminCmd, error) {
	if len(args) != 1 {
		return "", fmt.Errorf("%w: admin takes exactly one of: create, reset", ErrUsage)
	}
	switch cmd := AdminCmd(args[0]); cmd {
	case AdminCreate, AdminReset:
		return cmd, nil
	}
	return "", fmt.Errorf("%w: unknown admin command %q (want create or reset)", ErrUsage, args[0])
}

// Admin runs cmd against cfg.DatabaseURL, asking on out and reading the
// answers from in. Input is hidden for passwords when in is a terminal.
func Admin(ctx context.Context, cfg config.Config, cmd AdminCmd, in io.Reader, out io.Writer) error {
	pool, err := db.NewPool(ctx, db.PoolConfig{URL: cfg.DatabaseURL, MaxConns: cfg.DBMaxConns, MinConns: cfg.DBMinConns})
	if err != nil {
		return fmt.Errorf("creating database pool: %w", err)
	}
	defer pool.Close()

	console := adminscript.NewConsole(in, out)
	accounts := account.NewPostgresStore(pool)

	switch cmd {
	case AdminCreate:
		return adminscript.Create(ctx, console, accounts, out)
	case AdminReset:
		return adminscript.Reset(ctx, console, accounts, reset.NewPostgresStore(pool), out)
	}
	return fmt.Errorf("%w: unknown admin command %q", ErrUsage, cmd)
}
