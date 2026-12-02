package rooms

import (
	"context"
	"log/slog"
	"time"
)

// actionLogMessage is the message of every action line.
const actionLogMessage = "room action"

// SlogActionLogger writes one structured line per action entry (REQ-R035), through a
// slog logger. Each line carries user_id, action, room_id and time, where time is the
// action's time in RFC 3339. target_user_id is added only to a remove_member entry that
// has a target. A line never carries an invitation token or its digest, because
// ActionEntry has no field for either.
type SlogActionLogger struct {
	logger *slog.Logger
}

var _ ActionLogger = SlogActionLogger{}

// NewSlogActionLogger returns a writer to logger. A nil logger drops every line.
func NewSlogActionLogger(logger *slog.Logger) SlogActionLogger {
	if logger == nil {
		logger = slog.New(slog.DiscardHandler)
	}
	return SlogActionLogger{logger: logger}
}

// LogAction writes the entry as one info line.
func (l SlogActionLogger) LogAction(ctx context.Context, e ActionEntry) {
	attrs := []slog.Attr{
		slog.Int64("user_id", e.UserID),
		slog.String("action", string(e.Action)),
		slog.Int64("room_id", e.RoomID),
		slog.String("time", e.At.Format(time.RFC3339Nano)),
	}
	if e.Action == ActionRemoveMember && e.TargetUserID != 0 {
		attrs = append(attrs, slog.Int64("target_user_id", e.TargetUserID))
	}
	l.logger.LogAttrs(ctx, slog.LevelInfo, actionLogMessage, attrs...)
}
