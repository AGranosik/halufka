// Package app wires configuration, database and HTTP into the commands the
// binary offers: serve, migrate and healthcheck.
package app

import (
	"io"
	"log/slog"
)

// NewLogger returns a JSON logger whose timestamp key is "ts".
func NewLogger(w io.Writer, level slog.Level) *slog.Logger {
	return slog.New(slog.NewJSONHandler(w, &slog.HandlerOptions{
		Level: level,
		ReplaceAttr: func(groups []string, a slog.Attr) slog.Attr {
			if len(groups) == 0 && a.Key == slog.TimeKey {
				a.Key = "ts"
			}
			return a
		},
	}))
}
