package events

import (
	"fmt"
	"strings"
	"time"

	"github.com/AGranosik/halufka/backend/internal/rooms"
)

// The limits of an event's maximum number of users (REQ-E013).
const (
	minMaximumUsers = 2
	maxMaximumUsers = 50
)

// The limits of the team size of a football match (REQ-T016). It is also even.
const (
	minTeamSize = 2
	maxTeamSize = 50
)

// checkName normalises an event name and checks it with the room name rules, by
// reference (REQ-E008). The refusal wraps ErrValidation.
func checkName(name string) (string, error) {
	clean, err := rooms.ValidateName(name)
	if err != nil {
		return "", fmt.Errorf("%w: name: %w", ErrValidation, err)
	}
	return clean, nil
}

// checkMaximum checks a maximum number of users (REQ-E013).
func checkMaximum(n int) error {
	if n < minMaximumUsers || n > maxMaximumUsers {
		return fmt.Errorf("%w: maximum users must be from %d to %d", ErrValidation, minMaximumUsers, maxMaximumUsers)
	}
	return nil
}

// parseStartsAt reads a request time: an RFC 3339 timestamp with an offset ('Z' or
// +HH:MM, -HH:MM), at minute precision (REQ-E010, section 7.4). A time with no offset,
// with fractional seconds (including ".000"), or with non-zero seconds is refused. The
// result is in UTC (REQ-E011).
func parseStartsAt(s string) (time.Time, error) {
	if strings.Contains(s, ".") {
		return time.Time{}, fmt.Errorf("%w: time has fractional seconds", ErrValidation)
	}
	t, err := time.Parse(time.RFC3339, s)
	if err != nil {
		return time.Time{}, fmt.Errorf("%w: time is not an RFC 3339 timestamp with an offset", ErrValidation)
	}
	if t.Second() != 0 {
		return time.Time{}, fmt.Errorf("%w: time has seconds", ErrValidation)
	}
	return t.UTC(), nil
}

// passed reports whether the time of an event has passed at now. A time equal to now,
// to the minute, counts as passed (REQ-E014; OQ-E48 (a)).
func passed(startsAt, now time.Time) bool {
	return !startsAt.After(now.Truncate(time.Minute))
}

// checkFuture refuses a new time that has passed (REQ-E014, REQ-E034).
func checkFuture(startsAt, now time.Time) error {
	if passed(startsAt, now) {
		return fmt.Errorf("%w: time has passed", ErrValidation)
	}
	return nil
}

// checkTeamSize checks the team size of a football match: an even whole number from 2 to 50
// (REQ-T016).
func checkTeamSize(n int) error {
	if n < minTeamSize || n > maxTeamSize || n%2 != 0 {
		return fmt.Errorf("%w: team size must be an even number from %d to %d", ErrValidation, minTeamSize, maxTeamSize)
	}
	return nil
}

// checkTeamSizeFits refuses a team size above the maximum number of users (REQ-T018). An event
// with no type has team size 0, which always fits.
func checkTeamSizeFits(teamSize, maximum int) error {
	if teamSize > maximum {
		return fmt.Errorf("%w: team size is above the maximum users", ErrValidation)
	}
	return nil
}

// checkKind checks the type and the team size of a create, and returns them as they are stored
// (REQ-T010, REQ-T015 to REQ-T018, REQ-T050). A nil type is an event with no type, whose team
// size must be nil too. A football match needs a team size that fits the maximum, which is
// already checked.
func checkKind(eventType *string, teamSize *int, maximum int) (EventType, int, error) {
	if eventType == nil {
		if teamSize != nil {
			return TypeNone, 0, fmt.Errorf("%w: an event with no type has no team size", ErrValidation)
		}
		return TypeNone, 0, nil
	}
	if EventType(*eventType) != TypeFootballMatch {
		return TypeNone, 0, fmt.Errorf("%w: unknown event type", ErrValidation)
	}
	if teamSize == nil {
		return TypeNone, 0, fmt.Errorf("%w: a football match needs a team size", ErrValidation)
	}
	if err := checkTeamSize(*teamSize); err != nil {
		return TypeNone, 0, err
	}
	if err := checkTeamSizeFits(*teamSize, maximum); err != nil {
		return TypeNone, 0, err
	}
	return TypeFootballMatch, *teamSize, nil
}

// checkNewEvent checks the input of a create (REQ-E007, REQ-E008, REQ-E010, REQ-E013,
// REQ-E014), with its type and team size (REQ-T015 to REQ-T018). The clock time now is the
// application clock (REQ-E014).
func checkNewEvent(in CreateInput, now time.Time) (NewEvent, error) {
	name, err := checkName(in.Name)
	if err != nil {
		return NewEvent{}, err
	}
	if err := checkMaximum(in.MaximumUsers); err != nil {
		return NewEvent{}, err
	}
	startsAt, err := parseStartsAt(in.StartsAt)
	if err != nil {
		return NewEvent{}, err
	}
	if err := checkFuture(startsAt, now); err != nil {
		return NewEvent{}, err
	}
	eventType, teamSize, err := checkKind(in.Type, in.TeamSize, in.MaximumUsers)
	if err != nil {
		return NewEvent{}, err
	}
	return NewEvent{Name: name, StartsAt: startsAt, MaximumUsers: in.MaximumUsers, Type: eventType, TeamSize: teamSize}, nil
}

// editTeamSize returns the team size of ev after the change in (REQ-T017, REQ-T019). A change
// that does not carry the field keeps it. An event with no type takes only null. A football
// match takes a team size of REQ-T016, and refuses null (REQ-T019, derivation (1)).
func editTeamSize(ev Event, in OptionalInt) (int, error) {
	if !in.Set {
		return ev.TeamSize, nil
	}
	if ev.Type != TypeFootballMatch {
		if in.Value != nil {
			return 0, fmt.Errorf("%w: an event with no type has no team size", ErrValidation)
		}
		return ev.TeamSize, nil
	}
	if in.Value == nil {
		return 0, fmt.Errorf("%w: a football match needs a team size", ErrValidation)
	}
	if err := checkTeamSize(*in.Value); err != nil {
		return 0, err
	}
	return *in.Value, nil
}

// applyEdit returns ev with the fields of in that are set. Each set field is checked
// as on create (REQ-E034). The time is checked for the past only when it changes, so
// a save that keeps the stored time is not refused by that rule. The team size is checked
// against the maximum with the values after the change (REQ-T018, derivation (1)).
func applyEdit(ev Event, in EditInput, now time.Time) (Event, error) {
	next := ev
	if in.Name != nil {
		name, err := checkName(*in.Name)
		if err != nil {
			return Event{}, err
		}
		next.Name = name
	}
	if in.MaximumUsers != nil {
		if err := checkMaximum(*in.MaximumUsers); err != nil {
			return Event{}, err
		}
		next.MaximumUsers = *in.MaximumUsers
	}
	if in.StartsAt != nil {
		startsAt, err := parseStartsAt(*in.StartsAt)
		if err != nil {
			return Event{}, err
		}
		if !startsAt.Equal(ev.StartsAt) {
			if err := checkFuture(startsAt, now); err != nil {
				return Event{}, err
			}
		}
		next.StartsAt = startsAt
	}
	teamSize, err := editTeamSize(ev, in.TeamSize)
	if err != nil {
		return Event{}, err
	}
	next.TeamSize = teamSize
	if err := checkTeamSizeFits(next.TeamSize, next.MaximumUsers); err != nil {
		return Event{}, err
	}
	return next, nil
}

// checkSelection checks the users selected for a draw (REQ-T022): at least 2, no user twice,
// an even number, and exactly the team size of the event, read under the event lock. A team
// size is even and at least 2 (REQ-T016), so the last rule covers the others; they are kept so
// that each rule of REQ-T022 has its own reason.
func checkSelection(userIDs []int64, teamSize int) error {
	if len(userIDs) < 2 {
		return fmt.Errorf("%w: select at least 2 people", ErrValidation)
	}
	seen := make(map[int64]bool, len(userIDs))
	for _, id := range userIDs {
		if seen[id] {
			return fmt.Errorf("%w: a person is selected twice", ErrValidation)
		}
		seen[id] = true
	}
	if len(userIDs)%2 != 0 {
		return fmt.Errorf("%w: select an even number of people", ErrValidation)
	}
	if len(userIDs) != teamSize {
		return fmt.Errorf("%w: select exactly %d people", ErrValidation, teamSize)
	}
	return nil
}
