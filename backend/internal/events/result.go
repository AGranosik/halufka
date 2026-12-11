package events

import (
	"context"
	"errors"
	"fmt"
)

// ResultInput is the input of EV10 (REQ-M071): the draw that the result names, and the winning
// team as the request sends it. A nil WinningTeam clears the result (REQ-M030).
type ResultInput struct {
	DrawID      int64
	WinningTeam *string
}

// SetResult declares, changes or clears the result of a football match (REQ-M001, REQ-M030). It
// returns the current result after the request, and nil when the match has none.
func (s *Service) SetResult(ctx context.Context, userID, roomID, eventID int64, in ResultInput) (*Result, error) {
	return s.SetResultFrom(ctx, userID, roomID, eventID, func() (ResultInput, error) { return in, nil })
}

// SetResultFrom is SetResult with the input read by read. Only the event creator may (REQ-M010).
// It holds the event row lock from its first statement, and checks and stores the result in one
// transaction (REQ-M074). The refusals run in the order of REQ-M072: the event, the membership, the
// creator, the type (not_football_match), then the input is read and checked (validation_failed),
// then the clock is read once and the match must have finished (event_not_finished), have a draw
// (no_draw), and the request must name its latest draw (draw_not_latest). A request that passes
// every check and names the current result, or clears a match with no current result, stores no
// row and writes no line (REQ-M032).
func (s *Service) SetResultFrom(ctx context.Context, userID, roomID, eventID int64, read func() (ResultInput, error)) (*Result, error) {
	var out *Result
	var nr NewResult
	var stored int64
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
			return ErrResultNotFootballMatch
		}
		in, err := read()
		if err != nil {
			return err
		}
		team, err := checkWinningTeam(in.WinningTeam)
		if err != nil {
			return err
		}
		// The clock is read once, after the lock, for the finished check and for declaredAt (REQ-M074).
		nr = NewResult{EventID: eventID, DrawID: in.DrawID, WinningTeam: team, DeclaredBy: userID, DeclaredAt: s.now()}
		if !passed(ev.StartsAt, nr.DeclaredAt) {
			return ErrEventNotFinished
		}
		out, stored, err = applyResult(ctx, tx, nr)
		return err
	})
	if err != nil {
		return nil, fmt.Errorf("setting result: %w", err)
	}
	if stored != 0 {
		action := ActionDeclareResult
		if nr.WinningTeam == "" {
			action = ActionClearResult
		}
		s.log.LogAction(ctx, ActionEntry{
			UserID: userID, Action: action, RoomID: roomID, EventID: eventID, DrawID: nr.DrawID, ResultID: stored, At: nr.DeclaredAt,
		})
	}
	return out, nil
}

// applyResult checks the draw of nr and stores it, inside the transaction that holds the event row
// lock (REQ-M021, REQ-M074). It returns the current result after the request, nil for none, and the
// ID of the stored row, or 0 when the request changes nothing and no row is stored (REQ-M032).
func applyResult(ctx context.Context, tx Tx, nr NewResult) (*Result, int64, error) {
	if err := requireLatestDraw(ctx, tx, nr.EventID, nr.DrawID); err != nil {
		return nil, 0, err
	}
	current, err := currentResult(ctx, tx, nr.EventID)
	if err != nil {
		return nil, 0, err
	}
	if unchanged(current, nr.DrawID, nr.WinningTeam) {
		return current, 0, nil
	}
	id, err := tx.InsertResult(ctx, nr)
	if err != nil {
		return nil, 0, err
	}
	if nr.WinningTeam == "" {
		return nil, id, nil
	}
	return &Result{ID: id, DrawID: nr.DrawID, WinningTeam: nr.WinningTeam, DeclaredAt: nr.DeclaredAt}, id, nil
}

// checkWinningTeam reads the winning team of a request: "A" or "B", or nil for a clear, which is
// the empty team (REQ-M020, REQ-M072). Any other text is refused.
func checkWinningTeam(team *string) (Team, error) {
	if team == nil {
		return "", nil
	}
	switch t := Team(*team); t {
	case TeamA, TeamB:
		return t, nil
	default:
		return "", fmt.Errorf("%w: the winning team must be A, B or null", ErrValidation)
	}
}

// requireLatestDraw returns ErrNoDraw when eventID has no draw, and ErrDrawNotLatest when drawID is
// not its latest draw, the one with the highest ID (REQ-M021). A draw of another event, or an ID
// that names no draw, is not the latest draw of eventID.
func requireLatestDraw(ctx context.Context, tx Tx, eventID, drawID int64) error {
	latest, err := tx.LatestDrawID(ctx, eventID)
	if errors.Is(err, ErrNotFound) {
		return ErrNoDraw
	}
	if err != nil {
		return err
	}
	if drawID != latest {
		return ErrDrawNotLatest
	}
	return nil
}

// currentResult returns the current result of eventID: its result row with the highest ID, when
// that row names a winning team (REQ-M030). It returns nil when the event has no result row, or
// when its latest row is a clear.
func currentResult(ctx context.Context, tx Tx, eventID int64) (*Result, error) {
	r, err := tx.LatestResult(ctx, eventID)
	if errors.Is(err, ErrNotFound) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	if r.WinningTeam == "" {
		return nil, nil
	}
	return &r, nil
}

// unchanged reports whether a request for drawID and team changes nothing (REQ-M032): it names the
// team and the draw of the current result, or it clears a match with no current result.
func unchanged(current *Result, drawID int64, team Team) bool {
	if team == "" {
		return current == nil
	}
	return current != nil && current.DrawID == drawID && current.WinningTeam == team
}

// requireNoResult returns refusal when eventID has a current result (REQ-M022, REQ-M023).
func requireNoResult(ctx context.Context, tx Tx, eventID int64, refusal error) error {
	current, err := currentResult(ctx, tx, eventID)
	if err != nil {
		return err
	}
	if current != nil {
		return refusal
	}
	return nil
}

// resultAndDraw returns the current result of a football match and the latest draw that the page
// shows with it (REQ-M070, REQ-T052). EV9 refuses a draw while a result exists, and EV10 names only
// the latest draw, both under the event row lock (REQ-M022, REQ-M021, REQ-M074). So while a result
// exists, the draw it names is the latest draw. The page reads the result first and then the draw it
// names, so that under READ COMMITTED the two are of one moment and a result always names the draw
// of the page. With no current result, the page reads the latest draw, or none (REQ-T052).
func resultAndDraw(ctx context.Context, tx Tx, eventID int64) (*Result, *Draw, error) {
	result, err := currentResult(ctx, tx, eventID)
	if err != nil {
		return nil, nil, err
	}
	if result == nil {
		d, err := latestDraw(ctx, tx, eventID)
		return nil, d, err
	}
	d, err := tx.Draw(ctx, result.DrawID)
	if err != nil {
		return nil, nil, err
	}
	return result, &d, nil
}

// Points returns the points list of the room to an active member (PT1, REQ-M050 to REQ-M052,
// REQ-M076, REQ-PS050): every active member with their points and appearances, computed when read
// (REQ-M044, REQ-PS015).
func (s *Service) Points(ctx context.Context, userID, roomID int64) ([]MemberPoints, error) {
	var out []MemberPoints
	err := s.store.InTx(ctx, func(tx Tx) error {
		if err := tx.ActiveMember(ctx, roomID, userID); err != nil {
			return err
		}
		var err error
		out, err = tx.Points(ctx, roomID)
		return err
	})
	if err != nil {
		return nil, fmt.Errorf("reading points: %w", err)
	}
	return out, nil
}
