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
// the approved text of REQ-E018.
const (
	msgEventNotFound     = "This event is not available."
	msgEventNotCreator   = "Only the creator of this event can do this."
	msgEventCreatorLeave = "The creator cannot leave this event."
	msgEventCannotRemove = "The creator cannot be removed from the event."
	msgEventFull         = "This event is full."
	msgEventOver         = "This event has passed."
	msgEventMaxBelow     = "The maximum is below the number of participants."
	msgEventInvalid      = "Check the event details and try again."
	msgEventBadRequest   = "The request was not valid."
)

// eventActions are the event actions of routes EV1 to EV8 (docs/spec/events.md section
// 7.2). The writes take their body as a read function, which the service calls after the
// membership and creator checks (REQ-E076). *events.Service satisfies it.
type eventActions interface {
	CreateFrom(ctx context.Context, userID, roomID int64, read func() (events.CreateInput, error)) (events.Event, error)
	List(ctx context.Context, userID, roomID int64) ([]events.Event, error)
	Page(ctx context.Context, userID, roomID, eventID int64) (events.EventPage, error)
	EditFrom(ctx context.Context, userID, roomID, eventID int64, read func() (events.EditInput, error)) (events.Event, error)
	Delete(ctx context.Context, userID, roomID, eventID int64) error
	Join(ctx context.Context, userID, roomID, eventID int64) (events.JoinResult, error)
	Leave(ctx context.Context, userID, roomID, eventID int64) error
	Remove(ctx context.Context, userID, roomID, eventID, targetUserID int64) error
}

var _ eventActions = (*events.Service)(nil)

// mountEvents registers the event routes EV1 to EV8 on mux. It runs when EventStore and
// Resolver are set. The Origin check and the session guard are those of the room routes
// (REQ-E044, REQ-E045), and the action log writes to logger (REQ-E048).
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
}

// eventRoutes holds the collaborators of the event handlers.
type eventRoutes struct {
	actions eventActions
	logger  *slog.Logger
}

// createEventBody is the body of EV1. StartsAt is the request time (section 7.4).
type createEventBody struct {
	Name         string `json:"name"`
	StartsAt     string `json:"startsAt"`
	MaximumUsers int    `json:"maximumUsers"`
}

// editEventBody is the body of EV4. A field that is absent is not changed.
type editEventBody struct {
	Name         *string `json:"name"`
	StartsAt     *string `json:"startsAt"`
	MaximumUsers *int    `json:"maximumUsers"`
}

// eventJSON is an event as EV1 and EV4 return it, and as EV3 begins.
type eventJSON struct {
	ID               int64  `json:"id"`
	RoomID           int64  `json:"roomId"`
	Name             string `json:"name"`
	StartsAt         string `json:"startsAt"`
	MaximumUsers     int    `json:"maximumUsers"`
	ParticipantCount int    `json:"participantCount"`
}

// eventListItemJSON is an event of the EV2 list. It has no roomId (section 7.2).
type eventListItemJSON struct {
	ID               int64  `json:"id"`
	Name             string `json:"name"`
	StartsAt         string `json:"startsAt"`
	MaximumUsers     int    `json:"maximumUsers"`
	ParticipantCount int    `json:"participantCount"`
}

// participantJSON is one row of the EV3 participant list (REQ-E067).
type participantJSON struct {
	UserID    int64  `json:"userId"`
	Login     string `json:"login"`
	Name      string `json:"name"`
	Surname   string `json:"surname"`
	IsCreator bool   `json:"isCreator"`
}

// eventPageJSON is the body of EV3.
type eventPageJSON struct {
	eventJSON
	IsCreator     bool              `json:"isCreator"`
	IsParticipant bool              `json:"isParticipant"`
	ViewerRemoved bool              `json:"viewerRemoved"`
	Participants  []participantJSON `json:"participants"`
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

func toEventJSON(e events.Event, roomID int64) eventJSON {
	return eventJSON{
		ID: e.ID, RoomID: roomID, Name: e.Name, StartsAt: eventTime(e.StartsAt),
		MaximumUsers: e.MaximumUsers, ParticipantCount: e.ParticipantCount,
	}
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
		return events.CreateInput{Name: body.Name, StartsAt: body.StartsAt, MaximumUsers: body.MaximumUsers}, nil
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
	writeJSON(w, http.StatusOK, eventPageJSON{
		eventJSON:     toEventJSON(p.Event, roomID),
		IsCreator:     p.IsCreator,
		IsParticipant: p.IsParticipant,
		ViewerRemoved: p.ViewerRemoved,
		Participants:  parts,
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
		return events.EditInput{Name: body.Name, StartsAt: body.StartsAt, MaximumUsers: body.MaximumUsers}, nil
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

// fail answers a failed action with its status and code (REQ-E043). An error that no case
// names is an internal failure, logged, and answered with the generic envelope.
func (rt eventRoutes) fail(w http.ResponseWriter, r *http.Request, what string, err error) {
	ref, ok := eventRefusal(err)
	if !ok {
		failInternal(w, r, rt.logger, what, err)
		return
	}
	writeError(w, ref.status, ref.code, ref.message)
}

// eventRefusal maps an error of the event services to its status, code and message. It
// reports false for an error that no case names.
func eventRefusal(err error) (eventAnswer, bool) {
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
