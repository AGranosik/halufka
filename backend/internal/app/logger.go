// Package app wires configuration, database and HTTP into the commands the
// binary offers: serve, migrate and admin.
package app

import (
	"io"
	"log/slog"
)

// NewLogger returns a JSON logger whose timestamp key is "ts". Only the record's own
// time is renamed, which is the time value the handler adds. An attribute that is named
// "time" and holds a string, such as the action time of a room line
// (rooms.SlogActionLogger), keeps its name.
func NewLogger(w io.Writer, level slog.Level) *slog.Logger {
	return slog.New(slog.NewJSONHandler(w, &slog.HandlerOptions{
		Level: level,
		ReplaceAttr: func(groups []string, a slog.Attr) slog.Attr {
			if len(groups) == 0 && a.Key == slog.TimeKey && a.Value.Kind() == slog.KindTime {
				a.Key = "ts"
			}
			return a
		},
	}))
}
