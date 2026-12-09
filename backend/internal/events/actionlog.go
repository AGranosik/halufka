package events

import (
	"context"
	"log/slog"
	"time"
)

// Action names one successful event action that is logged (REQ-E048). The names are
// the spec writer's; the spec lists the actions in words.
type Action string

// The logged actions (REQ-E048): create, edit, delete, join, leave and remove a participant,
// the team draw of a football match (REQ-T057), and the result of a football match: a declaration
// or a change is declare_result, a clear is clear_result (REQ-M075). A change of the team size is
// an edit.
const (
	ActionCreate        Action = "create_event"
	ActionEdit          Action = "edit_event"
	ActionDelete        Action = "delete_event"
	ActionJoin          Action = "join_event"
	ActionLeave         Action = "leave_event"
	ActionRemove        Action = "remove_participant"
	ActionDrawTeams     Action = "draw_teams"
	ActionDeclareResult Action = "declare_result"
	ActionClearResult   Action = "clear_result"
)

// ActionEntry is the log entry of one successful action: the user, the action, the
// room, the event and the time (REQ-E048). It has no field for a login, a name, a
// surname or a team list, so the services cannot write them (REQ-E049, REQ-T057, REQ-M075).
type ActionEntry struct {
	UserID  int64
	Action  Action
	RoomID  int64
	EventID int64
	// TargetUserID is the removed participant's user ID. Only the remove entry sets it.
	TargetUserID int64
	// DrawID is the ID of the stored draw. The draw entry and the result entries set it
	// (REQ-T057, REQ-M075).
	DrawID int64
	// ResultID is the ID of the stored result row. Only the result entries set it (REQ-M075).
	ResultID int64
	At       time.Time
}

// ActionLogger writes the entries of the event actions. The HTTP layer wires the
// structured logger. A refused or unchanged action writes no entry (REQ-E048).
type ActionLogger interface {
	LogAction(ctx context.Context, e ActionEntry)
}

// discardLogger drops every entry. It is the logger of a service built without one.
type discardLogger struct{}

// LogAction drops the entry.
func (discardLogger) LogAction(context.Context, ActionEntry) {}

// SlogActionLogger writes one structured line per entry (REQ-E048), through a slog
// logger. Each line carries user_id, action, room_id, event_id and time; the remove
// line also carries target_user_id, the draw line draw_id (REQ-T057), and the result lines
// draw_id and result_id (REQ-M075).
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
		slog.Int64("event_id", e.EventID),
		slog.String("time", e.At.Format(time.RFC3339Nano)),
	}
	switch e.Action {
	case ActionRemove:
		attrs = append(attrs, slog.Int64("target_user_id", e.TargetUserID))
	case ActionDrawTeams:
		attrs = append(attrs, slog.Int64("draw_id", e.DrawID))
	case ActionDeclareResult, ActionClearResult:
		attrs = append(attrs, slog.Int64("draw_id", e.DrawID), slog.Int64("result_id", e.ResultID))
	}
	l.logger.LogAttrs(ctx, slog.LevelInfo, actionLogMessage, attrs...)
}

// actionLogMessage is the message of every action line.
const actionLogMessage = "event action"
