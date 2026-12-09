package httpapi

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"io"
	"log/slog"
	"net/http"
	"strconv"
	"time"

	"github.com/AGranosik/halufka/backend/internal/events"
	"github.com/AGranosik/halufka/backend/internal/rooms"
	"github.com/AGranosik/halufka/backend/internal/session"
)

// maxEventBody caps an event request body. A valid one is far smaller.
const maxEventBody = 4 << 10

// eventAnswer is the answer to a refused event request: the status, the code and the message.
type eventAnswer struct {
	status  int
	code    string
	message string
}

// TODO(copy-approval): every message below except msgEventFull is a short English
// placeholder. The copy is not approved (docs/spec/events.md section 7.3). msgEventFull is
// the approved text of REQ-E018. msgNotFootballMatch and msgSelectedNotParticipant are the
// PROPOSAL texts of docs/spec/event-types.md section 7.3, which the design step may change
// (REQ-T047).
const (
	msgEventNotFound          = "This event is not available."
	msgEventNotCreator        = "Only the creator of this event can do this."
	msgEventCreatorLeave      = "The creator cannot leave this event."
	msgEventCannotRemove      = "The creator cannot be removed from the event."
	msgEventFull              = "This event is full."
	msgEventOver              = "This event has passed."
	msgEventMaxBelow          = "The maximum is below the number of participants."
	msgEventInvalid           = "Check the event details and try again."
	msgEventBadRequest        = "The request was not valid."
	msgNotFootballMatch       = "Teams can be drawn only for a football match."
	msgSelectedNotParticipant = "Someone you selected is no longer in the event. Check the list and draw again."
)

// eventActions are the event actions of routes EV1 to EV8 (docs/spec/events.md section
// 7.2) and EV9 (docs/spec/event-types.md section 7.2). The writes take their body as a read
// function, which the service calls after the membership and creator checks (REQ-E076), and
// for EV9 after the type check (REQ-T055). *events.Service satisfies it.
type eventActions interface {
	CreateFrom(ctx context.Context, userID, roomID int64, read func() (events.CreateInput, error)) (events.Event, error)
	List(ctx context.Context, userID, roomID int64) ([]events.Event, error)
	Page(ctx context.Context, userID, roomID, eventID int64) (events.EventPage, error)
	EditFrom(ctx context.Context, userID, roomID, eventID int64, read func() (events.EditInput, error)) (events.Event, error)
	Delete(ctx context.Context, userID, roomID, eventID int64) error
	Join(ctx context.Context, userID, roomID, eventID int64) (events.JoinResult, error)
	Leave(ctx context.Context, userID, roomID, eventID int64) error
	Remove(ctx context.Context, userID, roomID, eventID, targetUserID int64) error
	DrawFrom(ctx context.Context, userID, roomID, eventID int64, read func() (events.DrawInput, error)) (events.Draw, error)
}

var _ eventActions = (*events.Service)(nil)

// mountEvents registers the event routes EV1 to EV10 and the points route PT1 on mux. It runs
// when EventStore and Resolver are set. The Origin check and the session guard are those of the
// room routes (REQ-E044, REQ-E045), and the action log writes to logger (REQ-E048, REQ-M075).
func mountEvents(mux *http.ServeMux, d Deps, logger *slog.Logger) {
	if d.EventStore == nil || d.Resolver == nil {
		return
	}
	origin := func(next http.Handler) http.Handler {
		return requireSameOrigin(d.TrustedProxy, next)
	}
	guard := rooms.NewGuard(origin, session.NewGuard(d.Resolver, authRefuser{logger: logger}))
	svc := events.NewService(d.EventStore, time.Now, events.NewSlogActionLogger(logger))
	mountEventRoutes(mux, guard, svc, logger)
	mountResultRoutes(mux, guard, svc, logger)
}

// mountEventRoutes registers the event routes over actions. The data-changing routes run the
// Origin check and then the session check; the reads run the session check only (REQ-E044).
func mountEventRoutes(mux *http.ServeMux, g rooms.Guard, actions eventActions, logger *slog.Logger) {
	rt := eventRoutes{actions: actions, logger: logger}

	mux.Handle("POST /api/v1/rooms/{id}/events", g.RequireOriginAndSession(http.HandlerFunc(rt.create)))
	mux.Handle("GET /api/v1/rooms/{id}/events", g.RequireSession(http.HandlerFunc(rt.list)))
	mux.HandleFunc("/api/v1/rooms/{id}/events", methodNotAllowed("GET, POST"))

	mux.Handle("GET /api/v1/rooms/{id}/events/{eventId}", g.RequireSession(http.HandlerFunc(rt.page)))
	mux.Handle("PATCH /api/v1/rooms/{id}/events/{eventId}", g.RequireOriginAndSession(http.HandlerFunc(rt.edit)))
	mux.Handle("DELETE /api/v1/rooms/{id}/events/{eventId}", g.RequireOriginAndSession(http.HandlerFunc(rt.delete)))
	mux.HandleFunc("/api/v1/rooms/{id}/events/{eventId}", methodNotAllowed("GET, PATCH, DELETE"))

	mux.Handle("POST /api/v1/rooms/{id}/events/{eventId}/join", g.RequireOriginAndSession(http.HandlerFunc(rt.join)))
	mux.HandleFunc("/api/v1/rooms/{id}/events/{eventId}/join", methodNotAllowed("POST"))

	mux.Handle("POST /api/v1/rooms/{id}/events/{eventId}/leave", g.RequireOriginAndSession(http.HandlerFunc(rt.leave)))
	mux.HandleFunc("/api/v1/rooms/{id}/events/{eventId}/leave", methodNotAllowed("POST"))

	mux.Handle("DELETE /api/v1/rooms/{id}/events/{eventId}/participants/{userId}", g.RequireOriginAndSession(http.HandlerFunc(rt.remove)))
	mux.HandleFunc("/api/v1/rooms/{id}/events/{eventId}/participants/{userId}", methodNotAllowed("DELETE"))

	// EV9 only adds draws; no route changes or removes a stored draw (REQ-T028, AC-T023).
	mux.Handle("POST /api/v1/rooms/{id}/events/{eventId}/draws", g.RequireOriginAndSession(http.HandlerFunc(rt.draw)))
	mux.HandleFunc("/api/v1/rooms/{id}/events/{eventId}/draws", methodNotAllowed("POST"))
}

// eventRoutes holds the collaborators of the event handlers.
type eventRoutes struct {
	actions eventActions
	logger  *slog.Logger
}

// createEventBody is the body of EV1. StartsAt is the request time (section 7.4). Type and
// TeamSize are nil when the body leaves them out or sends null (REQ-T050, REQ-T058); a team
// size that is not a JSON integer fails the decode.
type createEventBody struct {
	Name         string  `json:"name"`
	StartsAt     string  `json:"startsAt"`
	MaximumUsers int     `json:"maximumUsers"`
	Type         *string `json:"type"`
	TeamSize     *int    `json:"teamSize"`
}

// editEventBody is the body of EV4. A field that is absent is not changed. It has no type, so
// a body that sends one is refused as an unknown field (REQ-T051).
type editEventBody struct {
	Name         *string     `json:"name"`
	StartsAt     *string     `json:"startsAt"`
	MaximumUsers *int        `json:"maximumUsers"`
	TeamSize     optionalInt `json:"teamSize"`
}

// optionalInt is a JSON integer field that the body may leave out, send as null, or send with
// a number (REQ-T019, derivation (1)). The decoder calls UnmarshalJSON only for a field that
// the body carries, null included.
type optionalInt struct {
	set   bool
	value *int
}

// UnmarshalJSON marks the field as sent and decodes null or an integer.
func (o *optionalInt) UnmarshalJSON(b []byte) error {
	o.set = true
	return json.Unmarshal(b, &o.value)
}

// drawBody is the body of EV9 (REQ-T053).
type drawBody struct {
	UserIDs []int64 `json:"userIds"`
}

// eventKindJSON is the type and the team size of an event, which every event answer carries,
// as null for an event with no type (REQ-T050, REQ-T058).
type eventKindJSON struct {
	Type     *string `json:"type"`
	TeamSize *int    `json:"teamSize"`
}

// eventJSON is an event as EV1 and EV4 return it, and as EV3 begins.
type eventJSON struct {
	ID               int64  `json:"id"`
	RoomID           int64  `json:"roomId"`
	Name             string `json:"name"`
	StartsAt         string `json:"startsAt"`
	MaximumUsers     int    `json:"maximumUsers"`
	ParticipantCount int    `json:"participantCount"`
	eventKindJSON
}

// eventListItemJSON is an event of the EV2 list. It has no roomId (section 7.2).
type eventListItemJSON struct {
	ID               int64  `json:"id"`
	Name             string `json:"name"`
	StartsAt         string `json:"startsAt"`
	MaximumUsers     int    `json:"maximumUsers"`
	ParticipantCount int    `json:"participantCount"`
	eventKindJSON
}

// drawJSON is a draw as EV9 returns it and as latestDraw of EV3 carries it: team A, then team
// B, each with its members in the order of the store (event-types section 7.2).
type drawJSON struct {
	ID      int64      `json:"id"`
	DrawnAt string     `json:"drawnAt"`
	Teams   []teamJSON `json:"teams"`
}

// teamJSON is one team of a draw. Members is an empty list, not null, when nobody is shown.
type teamJSON struct {
	Team    string           `json:"team"`
	Members []teamMemberJSON `json:"members"`
}

// teamMemberJSON is a person in a drawn team (REQ-T030, REQ-T032).
type teamMemberJSON struct {
	UserID  int64  `json:"userId"`
	Login   string `json:"login"`
	Name    string `json:"name"`
	Surname string `json:"surname"`
	InEvent bool   `json:"inEvent"`
}

// participantJSON is one row of the EV3 participant list (REQ-E067).
type participantJSON struct {
	UserID    int64  `json:"userId"`
	Login     string `json:"login"`
	Name      string `json:"name"`
	Surname   string `json:"surname"`
	IsCreator bool   `json:"isCreator"`
}

// eventPageJSON is the body of EV3. LatestDraw is null for an event with no type and for a
// football match with no draw (REQ-T052). Result is always present: null for an event with no
// type and for a football match with no current result; otherwise it names LatestDraw (REQ-M070).
type eventPageJSON struct {
	eventJSON
	IsCreator     bool              `json:"isCreator"`
	IsParticipant bool              `json:"isParticipant"`
	ViewerRemoved bool              `json:"viewerRemoved"`
	Participants  []participantJSON `json:"participants"`
	LatestDraw    *drawJSON         `json:"latestDraw"`
	Result        *resultJSON       `json:"result"`
}

// joinJSON is the body of EV6.
type joinJSON struct {
	EventID int64  `json:"eventId"`
	Name    string `json:"name"`
	Joined  bool   `json:"joined"`
}

// eventTime formats a stored time as the response carries it: RFC 3339 in UTC, ending in Z
// (section 7.4).
func eventTime(t time.Time) string {
	return t.UTC().Format(time.RFC3339)
}

// drawTime formats the time of a draw, and the time of a result: RFC 3339 in UTC, ending in Z,
// to the second, with no fraction (event-types section 7.2; match results section 7.2).
func drawTime(t time.Time) string {
	return t.UTC().Truncate(time.Second).Format(time.RFC3339)
}

// toKindJSON returns the type and the team size of e, both null for an event with no type.
func toKindJSON(e events.Event) eventKindJSON {
	if e.Type == events.TypeNone {
		return eventKindJSON{}
	}
	eventType, teamSize := string(e.Type), e.TeamSize
	return eventKindJSON{Type: &eventType, TeamSize: &teamSize}
}

func toEventJSON(e events.Event, roomID int64) eventJSON {
	return eventJSON{
		ID: e.ID, RoomID: roomID, Name: e.Name, StartsAt: eventTime(e.StartsAt),
		MaximumUsers: e.MaximumUsers, ParticipantCount: e.ParticipantCount,
		eventKindJSON: toKindJSON(e),
	}
}

// drawToJSON returns the draw with team A first and team B second (REQ-T027).
func drawToJSON(d events.Draw) drawJSON {
	return drawJSON{
		ID:      d.ID,
		DrawnAt: drawTime(d.DrawnAt),
		Teams:   []teamJSON{toTeamJSON("A", d.TeamA), toTeamJSON("B", d.TeamB)},
	}
}

func toTeamJSON(team string, members []events.DrawMember) teamJSON {
	out := teamJSON{Team: team, Members: make([]teamMemberJSON, 0, len(members))}
	for _, m := range members {
		out.Members = append(out.Members, teamMemberJSON{
			UserID: m.UserID, Login: m.Login, Name: m.Name, Surname: m.Surname, InEvent: m.InEvent,
		})
	}
	return out
}

func (rt eventRoutes) create(w http.ResponseWriter, r *http.Request) {
	uid, roomID, ok := eventCaller(w, r)
	if !ok {
		return
	}
	raw := readEventBody(w, r)
	ev, err := rt.actions.CreateFrom(r.Context(), uid, roomID, func() (events.CreateInput, error) {
		var body createEventBody
		if err := raw.decode(&body); err != nil {
			return events.CreateInput{}, err
		}
		return events.CreateInput{
			Name: body.Name, StartsAt: body.StartsAt, MaximumUsers: body.MaximumUsers,
			Type: body.Type, TeamSize: body.TeamSize,
		}, nil
	})
	if err != nil {
		rt.fail(w, r, "creating event", err)
		return
	}
	writeJSON(w, http.StatusCreated, toEventJSON(ev, roomID))
}

func (rt eventRoutes) list(w http.ResponseWriter, r *http.Request) {
	uid, roomID, ok := eventCaller(w, r)
	if !ok {
		return
	}
	evs, err := rt.actions.List(r.Context(), uid, roomID)
	if err != nil {
		rt.fail(w, r, "listing events", err)
		return
	}
	items := make([]eventListItemJSON, 0, len(evs))
	for _, e := range evs {
		items = append(items, eventListItemJSON{
			ID: e.ID, Name: e.Name, StartsAt: eventTime(e.StartsAt),
			MaximumUsers: e.MaximumUsers, ParticipantCount: e.ParticipantCount,
			eventKindJSON: toKindJSON(e),
		})
	}
	writeJSON(w, http.StatusOK, struct {
		Events []eventListItemJSON `json:"events"`
	}{Events: items})
}

func (rt eventRoutes) page(w http.ResponseWriter, r *http.Request) {
	uid, roomID, eventID, ok := eventTarget(w, r)
	if !ok {
		return
	}
	p, err := rt.actions.Page(r.Context(), uid, roomID, eventID)
	if err != nil {
		rt.fail(w, r, "reading event", err)
		return
	}
	parts := make([]participantJSON, 0, len(p.Participants))
	for _, part := range p.Participants {
		parts = append(parts, participantJSON{
			UserID: part.UserID, Login: part.Login, Name: part.Name, Surname: part.Surname,
			IsCreator: part.Role == events.RoleCreator,
		})
	}
	var latest *drawJSON
	if p.LatestDraw != nil {
		d := drawToJSON(*p.LatestDraw)
		latest = &d
	}
	writeJSON(w, http.StatusOK, eventPageJSON{
		eventJSON:     toEventJSON(p.Event, roomID),
		IsCreator:     p.IsCreator,
		IsParticipant: p.IsParticipant,
		ViewerRemoved: p.ViewerRemoved,
		Participants:  parts,
		LatestDraw:    latest,
		Result:        toResultJSON(p.Result),
	})
}

func (rt eventRoutes) edit(w http.ResponseWriter, r *http.Request) {
	uid, roomID, eventID, ok := eventTarget(w, r)
	if !ok {
		return
	}
	raw := readEventBody(w, r)
	ev, err := rt.actions.EditFrom(r.Context(), uid, roomID, eventID, func() (events.EditInput, error) {
		var body editEventBody
		if err := raw.decode(&body); err != nil {
			return events.EditInput{}, err
		}
		return events.EditInput{
			Name: body.Name, StartsAt: body.StartsAt, MaximumUsers: body.MaximumUsers,
			TeamSize: events.OptionalInt{Set: body.TeamSize.set, Value: body.TeamSize.value},
		}, nil
	})
	if err != nil {
		rt.fail(w, r, "editing event", err)
		return
	}
	writeJSON(w, http.StatusOK, toEventJSON(ev, roomID))
}

func (rt eventRoutes) delete(w http.ResponseWriter, r *http.Request) {
	uid, roomID, eventID, ok := eventTarget(w, r)
	if !ok {
		return
	}
	if err := rt.actions.Delete(r.Context(), uid, roomID, eventID); err != nil {
		rt.fail(w, r, "deleting event", err)
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

func (rt eventRoutes) join(w http.ResponseWriter, r *http.Request) {
	uid, roomID, eventID, ok := eventTarget(w, r)
	if !ok {
		return
	}
	res, err := rt.actions.Join(r.Context(), uid, roomID, eventID)
	if err != nil {
		rt.fail(w, r, "joining event", err)
		return
	}
	writeJSON(w, http.StatusOK, joinJSON{EventID: res.EventID, Name: res.Name, Joined: res.Joined})
}

func (rt eventRoutes) leave(w http.ResponseWriter, r *http.Request) {
	uid, roomID, eventID, ok := eventTarget(w, r)
	if !ok {
		return
	}
	if err := rt.actions.Leave(r.Context(), uid, roomID, eventID); err != nil {
		rt.fail(w, r, "leaving event", err)
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

func (rt eventRoutes) remove(w http.ResponseWriter, r *http.Request) {
	uid, roomID, eventID, ok := eventTarget(w, r)
	if !ok {
		return
	}
	target, ok := eventPathID(w, r, "userId")
	if !ok {
		return
	}
	if err := rt.actions.Remove(r.Context(), uid, roomID, eventID, target); err != nil {
		rt.fail(w, r, "removing participant", err)
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

// draw runs EV9: the creator draws two teams from the selected participants, and the answer is
// the stored draw with 201 (REQ-T053).
func (rt eventRoutes) draw(w http.ResponseWriter, r *http.Request) {
	uid, roomID, eventID, ok := eventTarget(w, r)
	if !ok {
		return
	}
	raw := readEventBody(w, r)
	d, err := rt.actions.DrawFrom(r.Context(), uid, roomID, eventID, func() (events.DrawInput, error) {
		var body drawBody
		if err := raw.decode(&body); err != nil {
			return events.DrawInput{}, err
		}
		return events.DrawInput{UserIDs: body.UserIDs}, nil
	})
	if err != nil {
		rt.fail(w, r, "drawing teams", err)
		return
	}
	writeJSON(w, http.StatusCreated, drawToJSON(d))
}

// fail answers a failed action with its status and code (REQ-E043).
func (rt eventRoutes) fail(w http.ResponseWriter, r *http.Request, what string, err error) {
	writeEventFailure(w, r, rt.logger, what, err)
}

// writeEventFailure answers a failed event action with its status and code (REQ-E043). An error
// that no case names is an internal failure, logged to logger, and answered with the generic
// envelope.
func writeEventFailure(w http.ResponseWriter, r *http.Request, logger *slog.Logger, what string, err error) {
	ref, ok := eventRefusal(err)
	if !ok {
		failInternal(w, r, logger, what, err)
		return
	}
	writeError(w, ref.status, ref.code, ref.message)
}

// eventRefusal maps an error of the event services to its status, code and message. The refusals
// of a result come first, so that each one keeps its own text (resultRefusal). It reports false for
// an error that no case names.
func eventRefusal(err error) (eventAnswer, bool) {
	if ref, ok := resultRefusal(err); ok {
		return ref, true
	}
	switch {
	case errors.Is(err, events.ErrNotFound):
		return eventAnswer{http.StatusNotFound, "not_found", msgEventNotFound}, true
	case errors.Is(err, events.ErrNotCreator):
		return eventAnswer{http.StatusForbidden, "not_creator", msgEventNotCreator}, true
	case errors.Is(err, events.ErrCreatorCannotLeave):
		return eventAnswer{http.StatusConflict, "creator_cannot_leave", msgEventCreatorLeave}, true
	case errors.Is(err, events.ErrCannotRemoveCreator):
		return eventAnswer{http.StatusConflict, "cannot_remove_creator", msgEventCannotRemove}, true
	case errors.Is(err, events.ErrEventFull):
		return eventAnswer{http.StatusConflict, "event_full", msgEventFull}, true
	case errors.Is(err, events.ErrEventPassed):
		return eventAnswer{http.StatusConflict, "event_passed", msgEventOver}, true
	case errors.Is(err, events.ErrMaxBelowParticipants):
		return eventAnswer{http.StatusConflict, "max_below_participants", msgEventMaxBelow}, true
	case errors.Is(err, events.ErrNotFootballMatch):
		return eventAnswer{http.StatusConflict, "not_football_match", msgNotFootballMatch}, true
	case errors.Is(err, events.ErrSelectedNotParticipant):
		return eventAnswer{http.StatusConflict, "selected_not_participant", msgSelectedNotParticipant}, true
	case errors.Is(err, events.ErrValidation):
		return eventAnswer{http.StatusBadRequest, "validation_failed", msgEventInvalid}, true
	case errors.Is(err, errBadBody):
		return eventAnswer{http.StatusBadRequest, "validation_failed", msgEventBadRequest}, true
	}
	return eventAnswer{}, false
}

// eventCaller reads the signed-in user and the room ID of the request. When either is
// missing, the refusal is written and ok is false.
func eventCaller(w http.ResponseWriter, r *http.Request) (uid, roomID int64, ok bool) {
	u, ok := session.UserFrom(r.Context())
	if !ok {
		writeError(w, http.StatusUnauthorized, "unauthenticated", msgUnauthenticated)
		return 0, 0, false
	}
	roomID, ok = eventPathID(w, r, "id")
	return u.ID, roomID, ok
}

// eventTarget reads the signed-in user, the room ID and the event ID of the request.
func eventTarget(w http.ResponseWriter, r *http.Request) (uid, roomID, eventID int64, ok bool) {
	uid, roomID, ok = eventCaller(w, r)
	if !ok {
		return 0, 0, 0, false
	}
	eventID, ok = eventPathID(w, r, "eventId")
	return uid, roomID, eventID, ok
}

// eventPathID reads the integer path value name. A value that is not an integer is a
// validation error, refused before any action runs (REQ-E043).
func eventPathID(w http.ResponseWriter, r *http.Request, name string) (int64, bool) {
	id, err := strconv.ParseInt(r.PathValue(name), 10, 64)
	if err != nil {
		writeError(w, http.StatusBadRequest, "validation_failed", msgEventBadRequest)
		return 0, false
	}
	return id, true
}

// errBadBody is the refusal of a request body that is not one JSON object as the route
// expects it. It maps to 400 validation_failed, and its text is not shown.
var errBadBody = errors.New("httpapi: the event request body is not valid")

// eventBody is the request body of a write, read in full before the action. The read is
// bounded by maxEventBody. Its error, a body over the cap or a failed read, is kept here
// and refused by decode, so that the refusal comes after the membership and creator checks
// (REQ-E076).
type eventBody struct {
	raw []byte
	err error
}

// readEventBody reads the body of r, bounded by maxEventBody. It does not decode the body,
// and it refuses nothing: decode does that.
func readEventBody(w http.ResponseWriter, r *http.Request) eventBody {
	raw, err := io.ReadAll(http.MaxBytesReader(w, r.Body, maxEventBody))
	return eventBody{raw: raw, err: err}
}

// decode reads exactly one JSON object into v. Unknown fields, trailing data, a read error
// and a body over maxEventBody are refused with errBadBody. The decoder error is not shown.
func (b eventBody) decode(v any) error {
	if b.err != nil {
		return errBadBody
	}
	dec := json.NewDecoder(bytes.NewReader(b.raw))
	dec.DisallowUnknownFields()
	if err := dec.Decode(v); err != nil {
		return errBadBody
	}
	if err := dec.Decode(&struct{}{}); err == nil || !errors.Is(err, io.EOF) {
		return errBadBody
	}
	return nil
}
