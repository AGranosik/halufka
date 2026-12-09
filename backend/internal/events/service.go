// Package events holds the event feature of rooms: the rules of an event, its
// participations, and the actions on them (docs/spec/events.md). It needs no HTTP
// types; the httpapi package maps its errors to the envelope.
package events

import (
	"context"
	"errors"
	"fmt"
	"time"
)

// Service runs the event actions (REQ-E001 to REQ-E079), the team draw of a football match
// (REQ-T020 to REQ-T031), and its result and the points of a room (docs/spec/match-results.md).
// The caller runs the Origin check and the session check first (REQ-E044, REQ-E045). Each action
// takes the event row lock before it checks membership or participation (REQ-E080), and the
// refusals are checked in the order of REQ-E076, REQ-T055 and REQ-M072. intn is the random source
// of the draw (REQ-T026).
type Service struct {
	store Store
	now   func() time.Time
	log   ActionLogger
	intn  func(n int) (int, error)
}

// CreateInput is the input of Create. StartsAt is the text of the request time
// (section 7.4); Create parses it. Type is the type as the request sends it, and nil when
// the request has none or null (REQ-T050). TeamSize is nil when the request has none or
// null (REQ-T058).
type CreateInput struct {
	Name         string
	StartsAt     string
	MaximumUsers int
	Type         *string
	TeamSize     *int
}

// EditInput is the input of Edit. A nil field is not changed (REQ-E033 to REQ-E036). The
// team size is not changed when the request does not carry it (REQ-T019). There is no type:
// it cannot be changed (REQ-T011).
type EditInput struct {
	Name         *string
	StartsAt     *string
	MaximumUsers *int
	TeamSize     OptionalInt
}

// OptionalInt is an integer field of a change that the request may leave out, send as null,
// or send with a number (REQ-T019, derivation (1)).
type OptionalInt struct {
	// Set is true when the request carries the field.
	Set bool
	// Value is the number, or nil when the request carries null.
	Value *int
}

// EventPage is the event page as one member sees it (EV3, REQ-E067). ViewerRemoved is true
// only when the caller has no counted participation and was removed from the event (REQ-E021).
// LatestDraw is the latest draw of a football match, and nil for an event with no type or a
// football match with no draw (REQ-T052). Result is the current result of a football match, and
// nil for an event with no type or a match with no current result (REQ-M070). A result always
// names LatestDraw.
type EventPage struct {
	Event         Event
	IsCreator     bool
	IsParticipant bool
	ViewerRemoved bool
	Participants  []Participant
	LatestDraw    *Draw
	Result        *Result
}

// JoinResult is the answer of Join. Joined is false when the user was already a
// current participant, and nothing changed (REQ-E063).
type JoinResult struct {
	EventID int64
	Name    string
	Joined  bool
}

// NewService returns a Service that reads and writes through store and takes its times
// from now. It writes one log line per successful action to log; a nil log drops them. The
// draw takes its random numbers from crypto/rand (REQ-T026).
func NewService(store Store, now func() time.Time, log ActionLogger) *Service {
	if log == nil {
		log = discardLogger{}
	}
	return &Service{store: store, now: now, log: log, intn: cryptoIntn}
}

// Create stores a new event in the room, with the user as its creator and first
// participant, in one transaction (REQ-E001, REQ-E003, REQ-E005). The membership check
// runs before the input checks (REQ-E076).
func (s *Service) Create(ctx context.Context, userID, roomID int64, in CreateInput) (Event, error) {
	return s.CreateFrom(ctx, userID, roomID, func() (CreateInput, error) { return in, nil })
}

// CreateFrom is Create with the input read by read. The service calls read only after the
// membership check (REQ-E076), inside the transaction, and returns its error unchanged, so
// a body that cannot be read is refused only after the membership check.
func (s *Service) CreateFrom(ctx context.Context, userID, roomID int64, read func() (CreateInput, error)) (Event, error) {
	var out Event
	var at time.Time
	err := s.store.InTx(ctx, func(tx Tx) error {
		if err := tx.ActiveMember(ctx, roomID, userID); err != nil {
			return err
		}
		in, err := read()
		if err != nil {
			return err
		}
		at = s.now()
		ne, err := checkNewEvent(in, at)
		if err != nil {
			return err
		}
		ne.RoomID, ne.CreatedAt = roomID, at
		id, err := tx.InsertEvent(ctx, ne)
		if err != nil {
			return err
		}
		if err := tx.InsertParticipation(ctx, Participation{EventID: id, UserID: userID, Role: RoleCreator, JoinedAt: at}); err != nil {
			return err
		}
		out = Event{
			ID: id, RoomID: roomID, Name: ne.Name, StartsAt: ne.StartsAt, MaximumUsers: ne.MaximumUsers,
			ParticipantCount: 1, Type: ne.Type, TeamSize: ne.TeamSize,
		}
		return nil
	})
	if err != nil {
		return Event{}, fmt.Errorf("creating event: %w", err)
	}
	s.log.LogAction(ctx, ActionEntry{UserID: userID, Action: ActionCreate, RoomID: roomID, EventID: out.ID, At: at})
	return out, nil
}

// List returns the live events of the room to an active member, in the order of
// REQ-E040 (REQ-E039).
func (s *Service) List(ctx context.Context, userID, roomID int64) ([]Event, error) {
	var out []Event
	err := s.store.InTx(ctx, func(tx Tx) error {
		if err := tx.ActiveMember(ctx, roomID, userID); err != nil {
			return err
		}
		var err error
		out, err = tx.Events(ctx, roomID)
		return err
	})
	if err != nil {
		return nil, fmt.Errorf("listing events: %w", err)
	}
	return out, nil
}

// Page returns the event page to an active member: the event, the participant list, the
// caller's flags (REQ-E039, REQ-E067), and the latest draw and the current result of a football
// match (REQ-T032, REQ-T052, REQ-M050, REQ-M070).
func (s *Service) Page(ctx context.Context, userID, roomID, eventID int64) (EventPage, error) {
	var out EventPage
	err := s.store.InTx(ctx, func(tx Tx) error {
		if err := tx.ActiveMember(ctx, roomID, userID); err != nil {
			return err
		}
		ev, err := tx.Event(ctx, roomID, eventID)
		if err != nil {
			return err
		}
		parts, err := tx.Participants(ctx, eventID)
		if err != nil {
			return err
		}
		out = EventPage{Event: ev, Participants: parts}
		if ev.Type == TypeFootballMatch {
			if out.Result, out.LatestDraw, err = resultAndDraw(ctx, tx, eventID); err != nil {
				return err
			}
		}
		p, err := tx.CountedParticipation(ctx, eventID, userID)
		if errors.Is(err, ErrNotFound) {
			out.ViewerRemoved, err = removedFromEvent(ctx, tx, eventID, userID)
			return err
		}
		if err != nil {
			return err
		}
		out.IsParticipant = true
		out.IsCreator = p.Role == RoleCreator
		return nil
	})
	if err != nil {
		return EventPage{}, fmt.Errorf("reading event: %w", err)
	}
	return out, nil
}

// removedFromEvent reports whether userID was removed from eventID: the participation row with
// the latest joined_at ended as removed (REQ-E021). It is called only for a user with no counted
// participation (REQ-E081). A user who never participated, who left by themselves, or whose latest
// row is open (a rejoin) is not removed.
func removedFromEvent(ctx context.Context, tx Tx, eventID, userID int64) (bool, error) {
	reason, err := tx.LatestEndReason(ctx, eventID, userID)
	if errors.Is(err, ErrNotFound) {
		return false, nil
	}
	if err != nil {
		return false, err
	}
	return reason == EndRemoved, nil
}

// Edit changes the name, the time, the maximum or the team size of an event. Only its creator
// may (REQ-E033 to REQ-E036, REQ-T019). The refusals run in the order of REQ-E076: membership,
// the creator check, then the input with the team size rules (REQ-T016 to REQ-T018), then a new
// time of a football match with a current result (REQ-M023, REQ-M073), then the maximum against
// the seat count. The type is never changed (REQ-T011).
func (s *Service) Edit(ctx context.Context, userID, roomID, eventID int64, in EditInput) (Event, error) {
	return s.EditFrom(ctx, userID, roomID, eventID, func() (EditInput, error) { return in, nil })
}

// EditFrom is Edit with the input read by read. The service calls read only after the
// membership and creator checks (REQ-E076), inside the transaction, and returns its error
// unchanged.
func (s *Service) EditFrom(ctx context.Context, userID, roomID, eventID int64, read func() (EditInput, error)) (Event, error) {
	var out Event
	var at time.Time
	err := s.store.InTx(ctx, func(tx Tx) error {
		ev, err := tx.LockEvent(ctx, roomID, eventID)
		if err != nil {
			return err
		}
		if err := tx.ActiveMember(ctx, roomID, userID); err != nil {
			return err
		}
		if err := requireCreator(ctx, tx, eventID, userID); err != nil {
			return err
		}
		in, err := read()
		if err != nil {
			return err
		}
		at = s.now()
		next, err := applyEdit(ev, in, at)
		if err != nil {
			return err
		}
		if err := checkTimeChange(ctx, tx, ev, next); err != nil {
			return err
		}
		seats, err := tx.Seats(ctx, eventID)
		if err != nil {
			return err
		}
		if next.MaximumUsers < seats {
			return ErrMaxBelowParticipants
		}
		if err := tx.UpdateEvent(ctx, next); err != nil {
			return err
		}
		next.ParticipantCount = seats
		out = next
		return nil
	})
	if err != nil {
		return Event{}, fmt.Errorf("editing event: %w", err)
	}
	s.log.LogAction(ctx, ActionEntry{UserID: userID, Action: ActionEdit, RoomID: roomID, EventID: eventID, At: at})
	return out, nil
}

// checkTimeChange refuses a new time of a football match while it has a current result, so that the
// time that earned the points stays (REQ-M023). A time is new when it is another instant than the
// stored one; a save that keeps the stored time is not a change. An event with no type has no
// result, so it is not read.
func checkTimeChange(ctx context.Context, tx Tx, ev, next Event) error {
	if ev.Type != TypeFootballMatch || next.StartsAt.Equal(ev.StartsAt) {
		return nil
	}
	return requireNoResult(ctx, tx, ev.ID, ErrResultBlocksTimeChange)
}

// Delete soft-deletes an event: it is hidden, and every open participation of an account that
// is not soft-deleted ends as event_deleted, at the delete time (REQ-E037, REQ-E038). Only its
// creator may, and at any time (OQ-E56 (b)).
func (s *Service) Delete(ctx context.Context, userID, roomID, eventID int64) error {
	var at time.Time
	err := s.store.InTx(ctx, func(tx Tx) error {
		if _, err := tx.LockEvent(ctx, roomID, eventID); err != nil {
			return err
		}
		if err := tx.ActiveMember(ctx, roomID, userID); err != nil {
			return err
		}
		if err := requireCreator(ctx, tx, eventID, userID); err != nil {
			return err
		}
		at = s.now()
		if err := tx.EndOpenParticipations(ctx, eventID, at, EndEventDeleted); err != nil {
			return err
		}
		return tx.HideEvent(ctx, eventID, at)
	})
	if err != nil {
		return fmt.Errorf("deleting event: %w", err)
	}
	s.log.LogAction(ctx, ActionEntry{UserID: userID, Action: ActionDelete, RoomID: roomID, EventID: eventID, At: at})
	return nil
}

// Join adds the user to the event as a participant, at once (REQ-E015 to REQ-E022).
// A current participant gets joined false and nothing changes (REQ-E063). The refusals
// run in the order of REQ-E076, with event_passed before event_full (OQ-E47 (a)).
func (s *Service) Join(ctx context.Context, userID, roomID, eventID int64) (JoinResult, error) {
	var out JoinResult
	var at time.Time
	err := s.store.InTx(ctx, func(tx Tx) error {
		ev, err := tx.LockEvent(ctx, roomID, eventID)
		if err != nil {
			return err
		}
		if err := tx.ActiveMember(ctx, roomID, userID); err != nil {
			return err
		}
		out = JoinResult{EventID: eventID, Name: ev.Name}
		removed, err := tx.Removed(ctx, eventID, userID)
		if err != nil {
			return err
		}
		if removed {
			return ErrNotFound
		}
		current, err := isCurrent(ctx, tx, eventID, userID)
		if err != nil {
			return err
		}
		if current {
			return nil
		}
		at = s.now()
		if passed(ev.StartsAt, at) {
			return ErrEventPassed
		}
		seats, err := tx.Seats(ctx, eventID)
		if err != nil {
			return err
		}
		if seats >= ev.MaximumUsers {
			return ErrEventFull
		}
		// A former member's open row is not counted (REQ-E081), and the database allows one open
		// row per user and event (REQ-E023). So the join closes that row first, then adds the new
		// one, in this transaction under the event lock (REQ-E082).
		if err := tx.EndUncountedParticipation(ctx, eventID, userID, at, EndRoomMembershipEnded); err != nil {
			return err
		}
		if err := tx.InsertParticipation(ctx, Participation{EventID: eventID, UserID: userID, Role: RoleParticipant, JoinedAt: at}); err != nil {
			return err
		}
		out.Joined = true
		return nil
	})
	if err != nil {
		return JoinResult{}, fmt.Errorf("joining event: %w", err)
	}
	if out.Joined {
		s.log.LogAction(ctx, ActionEntry{UserID: userID, Action: ActionJoin, RoomID: roomID, EventID: eventID, At: at})
	}
	return out, nil
}

// Leave ends the user's participation as left (REQ-E024). The creator cannot leave, at
// any time (REQ-E025). A time equal to now, to the minute, counts as passed (OQ-E55 (b)).
func (s *Service) Leave(ctx context.Context, userID, roomID, eventID int64) error {
	var at time.Time
	err := s.store.InTx(ctx, func(tx Tx) error {
		ev, err := tx.LockEvent(ctx, roomID, eventID)
		if err != nil {
			return err
		}
		if err := tx.ActiveMember(ctx, roomID, userID); err != nil {
			return err
		}
		p, err := tx.CountedParticipation(ctx, eventID, userID)
		if err != nil {
			return err
		}
		if p.Role == RoleCreator {
			return ErrCreatorCannotLeave
		}
		at = s.now()
		if passed(ev.StartsAt, at) {
			return ErrEventPassed
		}
		return tx.EndParticipation(ctx, eventID, userID, at, EndLeft)
	})
	if err != nil {
		return fmt.Errorf("leaving event: %w", err)
	}
	s.log.LogAction(ctx, ActionEntry{UserID: userID, Action: ActionLeave, RoomID: roomID, EventID: eventID, At: at})
	return nil
}

// Remove ends a participant's participation as removed (REQ-E026, REQ-E065). Only the
// creator may. The creator's own participation cannot be removed, at any time (REQ-E027).
// The room membership of the target does not change.
func (s *Service) Remove(ctx context.Context, userID, roomID, eventID, targetUserID int64) error {
	var at time.Time
	err := s.store.InTx(ctx, func(tx Tx) error {
		ev, err := tx.LockEvent(ctx, roomID, eventID)
		if err != nil {
			return err
		}
		if err := tx.ActiveMember(ctx, roomID, userID); err != nil {
			return err
		}
		if err := requireCreator(ctx, tx, eventID, userID); err != nil {
			return err
		}
		target, err := tx.CountedParticipation(ctx, eventID, targetUserID)
		if err != nil {
			return err
		}
		if target.Role == RoleCreator {
			return ErrCannotRemoveCreator
		}
		at = s.now()
		if passed(ev.StartsAt, at) {
			return ErrEventPassed
		}
		return tx.EndParticipation(ctx, eventID, targetUserID, at, EndRemoved)
	})
	if err != nil {
		return fmt.Errorf("removing participant: %w", err)
	}
	s.log.LogAction(ctx, ActionEntry{UserID: userID, Action: ActionRemove, RoomID: roomID, EventID: eventID, TargetUserID: targetUserID, At: at})
	return nil
}

// requireCreator returns ErrNotCreator unless userID has the counted creator row of the
// event (REQ-E081). Once the creator is no longer an active member, the row is not counted,
// and nobody passes (REQ-E031).
func requireCreator(ctx context.Context, tx Tx, eventID, userID int64) error {
	p, err := tx.CountedParticipation(ctx, eventID, userID)
	if errors.Is(err, ErrNotFound) {
		return ErrNotCreator
	}
	if err != nil {
		return err
	}
	if p.Role != RoleCreator {
		return ErrNotCreator
	}
	return nil
}

// isCurrent reports whether userID has a counted participation of eventID (REQ-E063, REQ-E081).
func isCurrent(ctx context.Context, tx Tx, eventID, userID int64) (bool, error) {
	_, err := tx.CountedParticipation(ctx, eventID, userID)
	if errors.Is(err, ErrNotFound) {
		return false, nil
	}
	if err != nil {
		return false, err
	}
	return true, nil
}
