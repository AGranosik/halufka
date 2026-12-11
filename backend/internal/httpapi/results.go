package httpapi

import (
	"context"
	"encoding/json"
	"errors"
	"log/slog"
	"net/http"

	"github.com/AGranosik/halufka/backend/internal/events"
	"github.com/AGranosik/halufka/backend/internal/rooms"
)

// The messages of the result refusals. Each one except msgResultNotFootballMatch is the text of
// docs/spec/match-results.md section 7.3, which the user approved unchanged in the design step
// (REQ-M066). The spec has no text for not_football_match on EV10, so msgResultNotFootballMatch is
// a plain English message. The frontend shows its own text per code.
const (
	msgEventNotFinished       = "This match has not finished yet."
	msgNoDraw                 = "Draw teams before you declare a winner."
	msgDrawNotLatest          = "The teams have changed. Check them and declare the winner again."
	msgResultBlocksDraw       = "A winner has been declared. Clear the result to draw again."
	msgResultBlocksTimeChange = "A winner has been declared. Clear the result to change the time."
	msgResultNotFootballMatch = "A winner can be declared only for a football match."
)

// resultActions are the actions of routes EV10 and PT1 (docs/spec/match-results.md section 7.2).
// EV10 takes its body as a read function, which the service calls after the membership, creator
// and type checks (REQ-M072). *events.Service satisfies it.
type resultActions interface {
	SetResultFrom(ctx context.Context, userID, roomID, eventID int64, read func() (events.ResultInput, error)) (*events.Result, error)
	Points(ctx context.Context, userID, roomID int64) ([]events.MemberPoints, error)
}

var _ resultActions = (*events.Service)(nil)

// mountResultRoutes registers EV10 and PT1 over actions. EV10 changes data, so it runs the Origin
// check and then the session check; PT1 is a read and runs the session check only (REQ-E044,
// REQ-M072, REQ-M076). EV10 has no rate limit (none in the spec).
func mountResultRoutes(mux *http.ServeMux, g rooms.Guard, actions resultActions, logger *slog.Logger) {
	rt := resultRoutes{actions: actions, logger: logger}

	mux.Handle("PUT /api/v1/rooms/{id}/events/{eventId}/result", g.RequireOriginAndSession(http.HandlerFunc(rt.setResult)))
	mux.HandleFunc("/api/v1/rooms/{id}/events/{eventId}/result", methodNotAllowed(http.MethodPut))

	mux.Handle("GET /api/v1/rooms/{id}/points", g.RequireSession(http.HandlerFunc(rt.points)))
	mux.HandleFunc("/api/v1/rooms/{id}/points", methodNotAllowed(http.MethodGet))
}

// resultRoutes holds the collaborators of the EV10 and PT1 handlers.
type resultRoutes struct {
	actions resultActions
	logger  *slog.Logger
}

// resultBody is the body of EV10 (REQ-M071). Both keys are needed. A drawId that is missing, null
// or not a JSON integer, and a winningTeam that is missing or neither a string nor null, are
// refused as a bad body (REQ-M072 step (5)). The service checks the text of the team.
type resultBody struct {
	DrawID      *int64         `json:"drawId"`
	WinningTeam optionalString `json:"winningTeam"`
}

// optionalString is a JSON string field that the body may leave out, send as null, or send with a
// text. The decoder calls UnmarshalJSON only for a field that the body carries, null included.
type optionalString struct {
	set   bool
	value *string
}

// UnmarshalJSON marks the field as sent and decodes null or a string.
func (o *optionalString) UnmarshalJSON(b []byte) error {
	o.set = true
	return json.Unmarshal(b, &o.value)
}

// input returns the service input of the body, or errBadBody when a key is missing.
func (b resultBody) input() (events.ResultInput, error) {
	if b.DrawID == nil || !b.WinningTeam.set {
		return events.ResultInput{}, errBadBody
	}
	return events.ResultInput{DrawID: *b.DrawID, WinningTeam: b.WinningTeam.value}, nil
}

// resultJSON is a result as EV3 and EV10 return it (REQ-M070). declaredAt has the form of drawnAt:
// RFC 3339 in UTC with Z, to the second. Who declared is not returned (REQ-M050).
type resultJSON struct {
	ID          int64  `json:"id"`
	DrawID      int64  `json:"drawId"`
	WinningTeam string `json:"winningTeam"`
	DeclaredAt  string `json:"declaredAt"`
}

// toResultJSON returns the result as the API shows it, and nil for no result.
func toResultJSON(r *events.Result) *resultJSON {
	if r == nil {
		return nil
	}
	return &resultJSON{ID: r.ID, DrawID: r.DrawID, WinningTeam: string(r.WinningTeam), DeclaredAt: drawTime(r.DeclaredAt)}
}

// pointsRowJSON is one row of the PT1 list (REQ-M052, REQ-M076, REQ-PS050). appearances is always
// sent, 0 included. The win ratio is not sent: the browser computes it (REQ-PS052).
type pointsRowJSON struct {
	UserID      int64  `json:"userId"`
	Login       string `json:"login"`
	Name        string `json:"name"`
	Surname     string `json:"surname"`
	Points      int    `json:"points"`
	Appearances int    `json:"appearances"`
}

// setResult runs EV10: the creator declares, changes or clears the result of a football match.
// Every answer that is not refused is 200 with the current result, or null (REQ-M071, REQ-M032).
func (rt resultRoutes) setResult(w http.ResponseWriter, r *http.Request) {
	uid, roomID, eventID, ok := eventTarget(w, r)
	if !ok {
		return
	}
	raw := readEventBody(w, r)
	res, err := rt.actions.SetResultFrom(r.Context(), uid, roomID, eventID, func() (events.ResultInput, error) {
		var body resultBody
		if err := raw.decode(&body); err != nil {
			return events.ResultInput{}, err
		}
		return body.input()
	})
	if err != nil {
		writeEventFailure(w, r, rt.logger, "setting result", err)
		return
	}
	writeJSON(w, http.StatusOK, struct {
		Result *resultJSON `json:"result"`
	}{Result: toResultJSON(res)})
}

// points runs PT1: the points list of the room, with the appearances, in the order of the service
// (REQ-M052, REQ-M076, REQ-PS050).
func (rt resultRoutes) points(w http.ResponseWriter, r *http.Request) {
	uid, roomID, ok := eventCaller(w, r)
	if !ok {
		return
	}
	list, err := rt.actions.Points(r.Context(), uid, roomID)
	if err != nil {
		writeEventFailure(w, r, rt.logger, "reading points", err)
		return
	}
	rows := make([]pointsRowJSON, 0, len(list))
	for _, p := range list {
		rows = append(rows, pointsRowJSON{
			UserID: p.UserID, Login: p.Login, Name: p.Name, Surname: p.Surname, Points: p.Points, Appearances: p.Appearances,
		})
	}
	writeJSON(w, http.StatusOK, struct {
		Points []pointsRowJSON `json:"points"`
	}{Points: rows})
}

// resultRefusal maps the refusals of a result, and of a draw or a new time while a result exists,
// to their status, code and message (REQ-M071 to REQ-M073). It reports false for any other error.
func resultRefusal(err error) (eventAnswer, bool) {
	switch {
	case errors.Is(err, events.ErrResultNotFootballMatch):
		return eventAnswer{http.StatusConflict, "not_football_match", msgResultNotFootballMatch}, true
	case errors.Is(err, events.ErrEventNotFinished):
		return eventAnswer{http.StatusConflict, "event_not_finished", msgEventNotFinished}, true
	case errors.Is(err, events.ErrNoDraw):
		return eventAnswer{http.StatusConflict, "no_draw", msgNoDraw}, true
	case errors.Is(err, events.ErrDrawNotLatest):
		return eventAnswer{http.StatusConflict, "draw_not_latest", msgDrawNotLatest}, true
	case errors.Is(err, events.ErrResultBlocksDraw):
		return eventAnswer{http.StatusConflict, "result_declared", msgResultBlocksDraw}, true
	case errors.Is(err, events.ErrResultBlocksTimeChange):
		return eventAnswer{http.StatusConflict, "result_declared", msgResultBlocksTimeChange}, true
	}
	return eventAnswer{}, false
}
