package rooms

import (
	"log/slog"
	"net/http"
	"time"
)

// Handlers of the room routes R1 to R9 (spec section 7.1). The guard has run the
// Origin check and the session check before each of them. Each handler reads the
// request, calls its service, and maps the result or the error to the answer.

// roomBody is a room as the create, rename and list responses show it (REQ-R071).
type roomBody struct {
	ID          int64  `json:"id"`
	Name        string `json:"name"`
	Role        Role   `json:"role"`
	MemberCount int    `json:"memberCount"`
}

func roomSummaryBody(s RoomSummary) roomBody {
	return roomBody(s)
}

// nameBody is the body of the create and rename routes (REQ-R001, REQ-R029).
type nameBody struct {
	Name string `json:"name"`
}

// roomsBody is the body of the rooms list (R2). The list keeps the service's order.
type roomsBody struct {
	Rooms []roomBody `json:"rooms"`
}

// pageBody is the room page (R3). Invitation is absent for a member (ACCEPT-F6).
type pageBody struct {
	ID         int64           `json:"id"`
	Name       string          `json:"name"`
	Role       Role            `json:"role"`
	Members    []memberBody    `json:"members"`
	Invitation *invitationBody `json:"invitation,omitempty"`
}

// memberBody is a member as the member list shows it (REQ-R010).
type memberBody struct {
	UserID  int64  `json:"userId"`
	Login   string `json:"login"`
	Name    string `json:"name"`
	Surname string `json:"surname"`
	Role    Role   `json:"role"`
}

// invitationBody is the creator's view of the room's link (REQ-R055). It never holds
// the link itself. ExpiresAt is null when there is no active link.
type invitationBody struct {
	Active    bool       `json:"active"`
	ExpiresAt *time.Time `json:"expiresAt"`
}

// invitationLinkBody is the creation response of R8: the link, once (REQ-R055).
type invitationLinkBody struct {
	URL       string    `json:"url"`
	ExpiresAt time.Time `json:"expiresAt"`
}

// createRoom serves R1: POST /api/v1/rooms.
func (rt routes) createRoom(w http.ResponseWriter, r *http.Request) {
	uid, ok := userID(w, r)
	if !ok {
		return
	}
	var in nameBody
	if err := decodeBody(w, r, &in); err != nil {
		writeError(w, http.StatusBadRequest, codeValidation, msgInvalidRequest)
		return
	}
	out, err := rt.rooms.Create(r.Context(), uid, in.Name)
	if err != nil {
		rt.fail(w, r, err)
		return
	}
	writeJSON(w, http.StatusCreated, roomSummaryBody(out))
}

// listRooms serves R2: GET /api/v1/rooms.
func (rt routes) listRooms(w http.ResponseWriter, r *http.Request) {
	uid, ok := userID(w, r)
	if !ok {
		return
	}
	list, err := rt.rooms.List(r.Context(), uid)
	if err != nil {
		rt.fail(w, r, err)
		return
	}
	body := make([]roomBody, 0, len(list))
	for _, s := range list {
		body = append(body, roomSummaryBody(s))
	}
	writeJSON(w, http.StatusOK, roomsBody{Rooms: body})
}

// roomPage serves R3: GET /api/v1/rooms/{id}. The member list is written in the order
// the service gives it (REQ-R010, REQ-R074); it is not sorted again here.
func (rt routes) roomPage(w http.ResponseWriter, r *http.Request) {
	uid, roomID, ok := roomRequest(w, r)
	if !ok {
		return
	}
	p, err := rt.rooms.Page(r.Context(), uid, roomID)
	if err != nil {
		rt.fail(w, r, err)
		return
	}
	writeJSON(w, http.StatusOK, pageFromService(p))
}

// pageFromService builds the room page body. Invitation stays nil for a member, so
// the field is left out of the body.
func pageFromService(p RoomPage) pageBody {
	members := make([]memberBody, 0, len(p.Members))
	for _, m := range p.Members {
		members = append(members, memberBody(m))
	}
	body := pageBody{ID: p.ID, Name: p.Name, Role: p.Role, Members: members}
	if p.Invitation != nil {
		body.Invitation = &invitationBody{Active: p.Invitation.Active, ExpiresAt: p.Invitation.ExpiresAt}
	}
	return body
}

// renameRoom serves R4: PATCH /api/v1/rooms/{id}.
func (rt routes) renameRoom(w http.ResponseWriter, r *http.Request) {
	uid, roomID, ok := roomRequest(w, r)
	if !ok {
		return
	}
	var in nameBody
	if err := decodeBody(w, r, &in); err != nil {
		writeError(w, http.StatusBadRequest, codeValidation, msgInvalidRequest)
		return
	}
	out, err := rt.rooms.Rename(r.Context(), uid, roomID, in.Name)
	if err != nil {
		rt.fail(w, r, err)
		return
	}
	writeJSON(w, http.StatusOK, roomSummaryBody(out))
}

// deleteRoom serves R5: DELETE /api/v1/rooms/{id}.
func (rt routes) deleteRoom(w http.ResponseWriter, r *http.Request) {
	uid, roomID, ok := roomRequest(w, r)
	if !ok {
		return
	}
	if err := rt.rooms.Delete(r.Context(), uid, roomID); err != nil {
		rt.fail(w, r, err)
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

// leaveRoom serves R6: POST /api/v1/rooms/{id}/leave.
func (rt routes) leaveRoom(w http.ResponseWriter, r *http.Request) {
	uid, roomID, ok := roomRequest(w, r)
	if !ok {
		return
	}
	if err := rt.members.Leave(r.Context(), uid, roomID); err != nil {
		rt.fail(w, r, err)
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

// removeMember serves R7: DELETE /api/v1/rooms/{id}/members/{userId}.
func (rt routes) removeMember(w http.ResponseWriter, r *http.Request) {
	uid, roomID, ok := roomRequest(w, r)
	if !ok {
		return
	}
	target, ok := pathID(w, r, "userId")
	if !ok {
		return
	}
	if err := rt.members.Remove(r.Context(), uid, roomID, target); err != nil {
		rt.fail(w, r, err)
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

// createInvitation serves R8: PUT /api/v1/rooms/{id}/invitation. The link is in this
// response only: the server keeps its digest (REQ-R049, REQ-R055).
func (rt routes) createInvitation(w http.ResponseWriter, r *http.Request) {
	uid, roomID, ok := roomRequest(w, r)
	if !ok {
		return
	}
	out, err := rt.invitations.Create(r.Context(), uid, roomID)
	if err != nil {
		rt.fail(w, r, err)
		return
	}
	writeJSON(w, http.StatusCreated, invitationLinkBody(out))
}

// revokeInvitation serves R9: DELETE /api/v1/rooms/{id}/invitation. A room with no
// active link gets 204 too, with no change (REQ-R071).
func (rt routes) revokeInvitation(w http.ResponseWriter, r *http.Request) {
	uid, roomID, ok := roomRequest(w, r)
	if !ok {
		return
	}
	if err := rt.invitations.Revoke(r.Context(), uid, roomID); err != nil {
		rt.fail(w, r, err)
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

// fail answers a failed service call (see refusalFor). An unexpected failure is logged
// with the request id, and the client gets only the generic text.
func (rt routes) fail(w http.ResponseWriter, r *http.Request, err error) {
	ref := refusalFor(err)
	if ref.status == http.StatusInternalServerError {
		rt.logger.LogAttrs(r.Context(), slog.LevelError, "rooms: request failed",
			slog.String("request_id", w.Header().Get(headerRequestID)),
			slog.String("error", err.Error()),
		)
	}
	writeError(w, ref.status, ref.code, ref.message)
}
