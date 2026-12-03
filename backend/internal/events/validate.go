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

// checkNewEvent checks the input of a create (REQ-E007, REQ-E008, REQ-E010, REQ-E013,
// REQ-E014). The clock time now is the application clock (REQ-E014).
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
	return NewEvent{Name: name, StartsAt: startsAt, MaximumUsers: in.MaximumUsers}, nil
}

// applyEdit returns ev with the fields of in that are set. Each set field is checked
// as on create (REQ-E034). The time is checked for the past only when it changes, so
// a save that keeps the stored time is not refused by that rule.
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
	return next, nil
}
