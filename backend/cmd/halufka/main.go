// Command halufka is the API server, its migration runner and the admin script
// in one binary.
package main

import (
	"context"
	"errors"
	"fmt"
	"io"
	"net"
	"os"
	"os/signal"
	"syscall"

	"github.com/AGranosik/halufka/backend/internal/app"
	"github.com/AGranosik/halufka/backend/internal/config"
)

const usage = "usage: halufka serve | migrate up|status | admin create|reset"

func main() {
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	code := run(ctx, os.Args[1:], os.Stdin, os.Stdout, os.Stderr)
	stop()
	os.Exit(code)
}

// run returns the exit code: 0 ok, 1 runtime or configuration error, 2 usage.
func run(ctx context.Context, args []string, stdin io.Reader, stdout, stderr io.Writer) int {
	err := dispatch(ctx, args, stdin, stdout)
	switch {
	case err == nil:
		return 0
	case errors.Is(err, app.ErrUsage):
		_, _ = fmt.Fprintf(stderr, "halufka: %v\n%s\n", err, usage)
		return 2
	default:
		_, _ = fmt.Fprintf(stderr, "halufka: %v\n", err)
		return 1
	}
}

func dispatch(ctx context.Context, args []string, stdin io.Reader, stdout io.Writer) error {
	if len(args) == 0 {
		return fmt.Errorf("%w: missing command", app.ErrUsage)
	}
	switch args[0] {
	case "serve":
		cfg, err := config.Load(os.Getenv)
		if err != nil {
			return fmt.Errorf("loading configuration: %w", err)
		}
		ln, err := net.Listen("tcp", cfg.HTTPAddr)
		if err != nil {
			return fmt.Errorf("listening on %s: %w", cfg.HTTPAddr, err)
		}
		return app.Run(ctx, cfg, ln)
	case "migrate":
		cmd, err := app.ParseMigrateArgs(args[1:]) // before config.Load: usage errors need no environment
		if err != nil {
			return err
		}
		cfg, err := config.Load(os.Getenv)
		if err != nil {
			return fmt.Errorf("loading configuration: %w", err)
		}
		return app.Migrate(ctx, cfg, cmd, stdout)
	case "admin":
		cmd, err := app.ParseAdminArgs(args[1:])
		if err != nil {
			return err
		}
		cfg, err := config.Load(os.Getenv)
		if err != nil {
			return fmt.Errorf("loading configuration: %w", err)
		}
		return app.Admin(ctx, cfg, cmd, stdin, stdout)
	}
	return fmt.Errorf("%w: unknown command %q", app.ErrUsage, args[0])
}
