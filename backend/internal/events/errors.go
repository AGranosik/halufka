package events

import (
	"errors"
	"fmt"
)

// Errors of the event services. The HTTP layer maps each one to its status and code
// (spec section 7.2a). A refusal that is checked before any state change returns one
// of these and changes nothing.
var (
	// ErrNotFound is returned when the room or the event does not exist, is deleted or
	// is not in the room, when the caller is not an active member, when the caller or the
	// target is not a current participant where the case needs one, and when a joining
	// user was removed from the event. It maps to 404 not_found (REQ-E016, REQ-E021,
	// REQ-E024, REQ-E064, REQ-E065, REQ-E066).
	ErrNotFound = errors.New("events: not found")
	// ErrNotCreator is returned when an active member who is not the event creator tries a
	// creator-only action. It maps to 403 not_creator (REQ-E026, REQ-E033, REQ-E037).
	ErrNotCreator = errors.New("events: only the creator of the event can do this")
	// ErrCreatorCannotLeave is returned when the event creator tries to leave the event.
	// It maps to 409 creator_cannot_leave, at any time (REQ-E025).
	ErrCreatorCannotLeave = errors.New("events: the creator cannot leave the event")
	// ErrCannotRemoveCreator is returned when the event creator tries to remove own
	// participation. It maps to 409 cannot_remove_creator, at any time (REQ-E027).
	ErrCannotRemoveCreator = errors.New("events: the creator cannot be removed from the event")
	// ErrEventFull is returned when a join finds no free seat: the seat count has reached
	// the maximum. It maps to 409 event_full (REQ-E018).
	ErrEventFull = errors.New("events: the event is full")
	// ErrEventPassed is returned when the time of the event has passed (a time equal to
	// now, to the minute, counts as passed). It maps to 409 event_passed (REQ-E020, REQ-E024,
	// REQ-E026).
	ErrEventPassed = errors.New("events: the time of the event has passed")
	// ErrMaxBelowParticipants is returned when an edit sets the maximum below the seat
	// count. It maps to 409 max_below_participants (REQ-E035).
	ErrMaxBelowParticipants = errors.New("events: the maximum is below the number of participants")
	// ErrNotFootballMatch is returned when the creator draws teams on an event with no type.
	// It maps to 409 not_football_match (REQ-T054).
	ErrNotFootballMatch = errors.New("events: teams can be drawn only for a football match")
	// ErrSelectedNotParticipant is returned when a draw selects a user who is not a current
	// participant of the event at the time of the draw. It maps to 409 selected_not_participant
	// (REQ-T021).
	ErrSelectedNotParticipant = errors.New("events: a selected user is not a participant of the event")
	// ErrValidation is returned when a name, a time, a maximum, a type, a team size or the
	// selection of a draw is not accepted, or a time is not a request time (REQ-E008, REQ-E010,
	// REQ-E013, REQ-E014, REQ-E034, REQ-T015 to REQ-T018, REQ-T022, REQ-T050). It maps to 400
	// validation_failed. Each refusal wraps it with the reason.
	ErrValidation = errors.New("events: validation failed")
	// ErrResultNotFootballMatch is returned when the creator sends a result for an event with no
	// type. It maps to 409 not_football_match, the code of ErrNotFootballMatch, with the text of a
	// result (REQ-M002, REQ-M071).
	ErrResultNotFootballMatch = errors.New("events: a winner can be declared only for a football match")
	// ErrEventNotFinished is returned when a result is sent before the time of the football match
	// has passed (a time equal to now, to the minute, counts as passed). It maps to 409
	// event_not_finished (REQ-M012).
	ErrEventNotFinished = errors.New("events: the match has not finished yet")
	// ErrNoDraw is returned when a result is sent for a football match with no draw. It maps to
	// 409 no_draw (REQ-M021).
	ErrNoDraw = errors.New("events: the match has no draw")
	// ErrDrawNotLatest is returned when a result names a draw that is not the latest draw of the
	// football match. It maps to 409 draw_not_latest (REQ-M021).
	ErrDrawNotLatest = errors.New("events: the draw is not the latest draw of the match")
	// ErrResultDeclared is returned when a football match has a current result and the action
	// would change its teams or its time. It maps to 409 result_declared (REQ-M022, REQ-M023).
	// The draw returns ErrResultBlocksDraw and the edit ErrResultBlocksTimeChange; both wrap it.
	ErrResultDeclared = errors.New("events: a winner has been declared")
	// ErrResultBlocksDraw is ErrResultDeclared for a draw (REQ-M022, REQ-M073).
	ErrResultBlocksDraw = fmt.Errorf("%w: clear the result to draw again", ErrResultDeclared)
	// ErrResultBlocksTimeChange is ErrResultDeclared for a new time (REQ-M023, REQ-M073).
	ErrResultBlocksTimeChange = fmt.Errorf("%w: clear the result to change the time", ErrResultDeclared)
)
