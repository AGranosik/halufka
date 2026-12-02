package rooms

import (
	"context"
	"time"
)

// Action names one successful room action that is logged (REQ-R035). The spec lists
// the actions in words, so the names here are the spec writer's.
type Action string

// The logged actions (REQ-R035). "create or revoke an invitation link" is two actions here.
const (
	ActionCreateRoom       Action = "create_room"
	ActionRenameRoom       Action = "rename_room"
	ActionDeleteRoom       Action = "delete_room"
	ActionJoinRoom         Action = "join_room"
	ActionLeaveRoom        Action = "leave_room"
	ActionRemoveMember     Action = "remove_member"
	ActionCreateInvitation Action = "create_invitation"
	ActionRevokeInvitation Action = "revoke_invitation"
)

// ActionEntry is the log entry of one successful action: the user, the action, the room
// and the time (REQ-R035). It has no field for an invitation token, nor for a login, a
// name or a surname, so the services cannot write them (REQ-R036).
type ActionEntry struct {
	UserID int64
	Action Action
	RoomID int64
	At     time.Time
	// TargetUserID is the removed member's user ID. Only the remove_member entry sets it
	// (REQ-R035). Zero means no target: the database assigns user IDs from 1, so zero
	// names no user.
	TargetUserID int64
}

// ActionLogger writes the entries of the room actions. The HTTP layer wires the real
// logger. A refused action and a failed action write no entry.
type ActionLogger interface {
	LogAction(ctx context.Context, e ActionEntry)
}

// Option configures a service built by its constructor.
type Option func(*options)

type options struct {
	logger ActionLogger
}

// WithActionLogger sets the logger that receives the service's action entries. A nil
// logger leaves the service without one.
func WithActionLogger(l ActionLogger) Option {
	return func(o *options) {
		if l != nil {
			o.logger = l
		}
	}
}

// newActionLogger applies opts and returns the logger of a service. Without
// WithActionLogger, the service logs to a logger that drops every entry.
func newActionLogger(opts []Option) ActionLogger {
	o := options{logger: discardLogger{}}
	for _, opt := range opts {
		opt(&o)
	}
	return o.logger
}

// discardLogger drops every entry.
type discardLogger struct{}

// LogAction drops the entry.
func (discardLogger) LogAction(context.Context, ActionEntry) {}
