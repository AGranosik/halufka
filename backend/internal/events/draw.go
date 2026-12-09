package events

import (
	"context"
	"crypto/rand"
	"errors"
	"fmt"
	"math/big"
	"slices"
	"time"
)

// DrawInput is the input of a draw (EV9): the IDs of the selected users (REQ-T021, REQ-T053).
type DrawInput struct {
	UserIDs []int64
}

// Draw splits the selected participants of a football match into two teams of the same size
// and stores the draw (REQ-T020 to REQ-T026, REQ-T029).
func (s *Service) Draw(ctx context.Context, userID, roomID, eventID int64, in DrawInput) (Draw, error) {
	return s.DrawFrom(ctx, userID, roomID, eventID, func() (DrawInput, error) { return in, nil })
}

// DrawFrom is Draw with the input read by read. Only the event creator may draw (REQ-T020).
// The draw holds the event row lock from its first statement, checks the selection and stores
// the draw in one transaction (REQ-T056). The refusals run in the order of REQ-T055: the event,
// the membership, the creator, the type (409 not_football_match), then the input is read and
// checked against the team size stored now (400 validation_failed), then the match must have no
// current result (409 result_declared, REQ-M022, REQ-M073), then every selected user must be a
// current participant (409 selected_not_participant). The draw time is read from the
// application clock after the lock is taken (REQ-T029). The stored draw is read back, so the
// answer is the draw as the event page shows it.
func (s *Service) DrawFrom(ctx context.Context, userID, roomID, eventID int64, read func() (DrawInput, error)) (Draw, error) {
	var out Draw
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
		if ev.Type != TypeFootballMatch {
			return ErrNotFootballMatch
		}
		in, err := read()
		if err != nil {
			return err
		}
		if err := checkSelection(in.UserIDs, ev.TeamSize); err != nil {
			return err
		}
		if err := requireNoResult(ctx, tx, eventID, ErrResultBlocksDraw); err != nil {
			return err
		}
		if err := requireParticipants(ctx, tx, eventID, in.UserIDs); err != nil {
			return err
		}
		at = s.now()
		out, err = s.storeDraw(ctx, tx, NewDraw{EventID: eventID, DrawnBy: userID, DrawnAt: at}, in.UserIDs)
		return err
	})
	if err != nil {
		return Draw{}, fmt.Errorf("drawing teams: %w", err)
	}
	s.log.LogAction(ctx, ActionEntry{UserID: userID, Action: ActionDrawTeams, RoomID: roomID, EventID: eventID, DrawID: out.ID, At: at})
	return out, nil
}

// storeDraw splits userIDs into the two teams of nd, stores the draw, and reads it back.
func (s *Service) storeDraw(ctx context.Context, tx Tx, nd NewDraw, userIDs []int64) (Draw, error) {
	var err error
	nd.TeamA, nd.TeamB, err = splitTeams(userIDs, s.intn)
	if err != nil {
		return Draw{}, err
	}
	id, err := tx.InsertDraw(ctx, nd)
	if err != nil {
		return Draw{}, err
	}
	return tx.Draw(ctx, id)
}

// requireParticipants returns ErrSelectedNotParticipant unless every user of userIDs has a
// counted participation of eventID now (REQ-T021, REQ-E081).
func requireParticipants(ctx context.Context, tx Tx, eventID int64, userIDs []int64) error {
	parts, err := tx.Participants(ctx, eventID)
	if err != nil {
		return err
	}
	current := make(map[int64]bool, len(parts))
	for _, p := range parts {
		current[p.UserID] = true
	}
	for _, id := range userIDs {
		if !current[id] {
			return ErrSelectedNotParticipant
		}
	}
	return nil
}

// latestDraw returns the latest draw of eventID (REQ-T029), or nil when it has none (REQ-T052).
func latestDraw(ctx context.Context, tx Tx, eventID int64) (*Draw, error) {
	id, err := tx.LatestDrawID(ctx, eventID)
	if errors.Is(err, ErrNotFound) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	d, err := tx.Draw(ctx, id)
	if err != nil {
		return nil, err
	}
	return &d, nil
}

// splitTeams puts each of userIDs into team A or team B, half each (REQ-T024, REQ-T025). It
// shuffles a copy with Fisher-Yates and gives the first half to team A. intn(n) returns a
// uniform number from 0 to n-1. With a uniform intn every order of userIDs is equally likely,
// and each split into two halves comes from the same number of orders, so every split is
// equally likely (REQ-T026). userIDs has an even length (checkSelection).
func splitTeams(userIDs []int64, intn func(n int) (int, error)) (teamA, teamB []int64, err error) {
	order := slices.Clone(userIDs)
	for i := len(order) - 1; i > 0; i-- {
		j, err := intn(i + 1)
		if err != nil {
			return nil, nil, err
		}
		if j < 0 || j > i {
			return nil, nil, fmt.Errorf("random number %d is not from 0 to %d", j, i)
		}
		order[i], order[j] = order[j], order[i]
	}
	half := len(order) / 2
	return order[:half:half], order[half:], nil
}

// cryptoIntn returns a uniform random number from 0 to n-1, from crypto/rand (REQ-T026). n is
// at least 1.
func cryptoIntn(n int) (int, error) {
	v, err := rand.Int(rand.Reader, big.NewInt(int64(n)))
	if err != nil {
		return 0, fmt.Errorf("reading the random source: %w", err)
	}
	return int(v.Int64()), nil
}
