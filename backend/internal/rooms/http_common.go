package rooms

import (
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"strconv"

	"github.com/AGranosik/halufka/backend/internal/session"
)

const (
	contentTypeJSON = "application/json; charset=utf-8"
	// headerRequestID is set by httpapi's request-id middleware, which runs before
	// the room routes. The error envelope copies it.
	headerRequestID = "X-Request-Id"
	// maxRoomBody caps a room request body. A valid one is far smaller.
	maxRoomBody = 4 << 10
)

// Error codes of the envelope (spec section 7.2). The auth codes are reused where
// the auth module already has them.
const (
	codeValidation          = "validation_failed"
	codeUnauthenticated     = "unauthenticated"
	codeNotFound            = "not_found"
	codeNotCreator          = "not_creator"
	codeCreatorCannotLeave  = "creator_cannot_leave"
	codeCannotRemoveCreator = "cannot_remove_creator"
	codeRoomLimit           = "room_limit_reached"
	codeRoomFull            = "room_full"
	codeInvitationNotValid  = "invitation_not_valid"
	codeRateLimited         = "rate_limited"
	codeMethodNotAllowed    = "method_not_allowed"
	codeInternal            = "internal"
)

// Messages of the envelope. Each one is the text of a key in handoff section 5 of
// docs/design/rooms/handoff.md, so that the copy has one source. msgInvalidRequest
// has no key there: a request that is not valid JSON or has a bad path value.
const (
	msgNameNotAccepted    = "The name was not accepted. Check it and try again." // rooms.form.error.server
	msgNotAvailable       = "This room is not available."                        // notFound.title
	msgNotCreator         = "Only the creator of this room can do this."         // common.error.notCreator
	msgCreatorCannotLeave = "The creator cannot leave a room. Delete the room instead."
	msgCannotRemove       = "The creator cannot be removed from the room."
	msgRoomLimit          = "You have reached the limit of 20 rooms." // common.given.limit
	msgRoomFull           = "This room is full."                      // common.given.full
	msgLinkNotValid       = "This link is not valid."                 // invalid.heading
	msgRateLimited        = "Too many attempts. Try again later."     // rate.reused.title
	msgServer             = "Something went wrong on our side. Try again."
	msgSessionEnded       = "Your session has ended. Log in again." // session.reused.notice
	msgInvalidRequest     = "The request was not valid."
	msgMethodNotAllowed   = "method not allowed"
)

// errNoClientAddr is returned when the client address function gives no address.
var errNoClientAddr = errors.New("rooms: no client address")

// errorBody is the error envelope: { "error": { code, message, requestId } }.
type errorBody struct {
	Error errorDetail `json:"error"`
}

type errorDetail struct {
	Code      string `json:"code"`
	Message   string `json:"message"`
	RequestID string `json:"requestId"`
}

// writeJSON writes v as the JSON body. An encode or write error means the client
// is gone; there is nobody left to tell.
func writeJSON(w http.ResponseWriter, status int, v any) {
	w.Header().Set("Content-Type", contentTypeJSON)
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(v)
}

// writeError writes the error envelope. The request id is read from the response
// header that the request-id middleware set.
func writeError(w http.ResponseWriter, status int, code, message string) {
	writeJSON(w, status, errorBody{Error: errorDetail{
		Code:      code,
		Message:   message,
		RequestID: w.Header().Get(headerRequestID),
	}})
}

// methodNotAllowed answers a request whose method no route of the path accepts.
// allow lists the accepted methods, for the Allow header.
func methodNotAllowed(allow string) http.HandlerFunc {
	return func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Allow", allow)
		writeError(w, http.StatusMethodNotAllowed, codeMethodNotAllowed, msgMethodNotAllowed)
	}
}

// decodeBody reads exactly one JSON object into v. Unknown fields, trailing data
// and a body over maxRoomBody are errors. The error is never shown or logged: a
// decoder error can quote part of the body, and a token body holds a token.
func decodeBody(w http.ResponseWriter, r *http.Request, v any) error {
	dec := json.NewDecoder(http.MaxBytesReader(w, r.Body, maxRoomBody))
	dec.DisallowUnknownFields()
	if err := dec.Decode(v); err != nil {
		return fmt.Errorf("decoding body: %w", err)
	}
	if err := dec.Decode(&struct{}{}); !errors.Is(err, io.EOF) {
		return errors.New("decoding body: trailing data")
	}
	return nil
}

// pathID reads the integer path value name. A value that is not an integer is a
// validation error: the request is refused before any service is called.
func pathID(w http.ResponseWriter, r *http.Request, name string) (int64, bool) {
	id, err := strconv.ParseInt(r.PathValue(name), 10, 64)
	if err != nil {
		writeError(w, http.StatusBadRequest, codeValidation, msgInvalidRequest)
		return 0, false
	}
	return id, true
}

// userID returns the signed-in user that the guard put in the request. The guard
// runs before every handler that calls it, so a missing user is refused as
// unauthenticated rather than trusted.
func userID(w http.ResponseWriter, r *http.Request) (int64, bool) {
	u, ok := session.UserFrom(r.Context())
	if !ok {
		writeError(w, http.StatusUnauthorized, codeUnauthenticated, msgSessionEnded)
		return 0, false
	}
	return u.ID, true
}

// roomRequest reads the signed-in user and the room ID of the request. When either
// is missing, the refusal is already written and ok is false.
func roomRequest(w http.ResponseWriter, r *http.Request) (uid, roomID int64, ok bool) {
	uid, ok = userID(w, r)
	if !ok {
		return 0, 0, false
	}
	roomID, ok = pathID(w, r, "id")
	return uid, roomID, ok
}

// refusal is the answer to a failed service call: the status, the code and the message.
type refusal struct {
	status  int
	code    string
	message string
}

// refusalFor maps an error of the room services to its answer (spec section 7.2).
// An error that no case names is an internal failure, and its text is not shown.
func refusalFor(err error) refusal {
	switch {
	case errors.Is(err, ErrNotFound):
		return refusal{http.StatusNotFound, codeNotFound, msgNotAvailable}
	case errors.Is(err, ErrNotCreator):
		return refusal{http.StatusForbidden, codeNotCreator, msgNotCreator}
	case errors.Is(err, ErrCreatorCannotLeave):
		return refusal{http.StatusConflict, codeCreatorCannotLeave, msgCreatorCannotLeave}
	case errors.Is(err, ErrCannotRemoveCreator):
		return refusal{http.StatusConflict, codeCannotRemoveCreator, msgCannotRemove}
	case errors.Is(err, ErrRoomLimitReached):
		return refusal{http.StatusConflict, codeRoomLimit, msgRoomLimit}
	case errors.Is(err, ErrRoomFull):
		return refusal{http.StatusConflict, codeRoomFull, msgRoomFull}
	case errors.Is(err, ErrInvitationNotValid):
		return refusal{http.StatusNotFound, codeInvitationNotValid, msgLinkNotValid}
	case errors.Is(err, ErrMalformedToken):
		return refusal{http.StatusBadRequest, codeValidation, msgLinkNotValid}
	case errors.Is(err, ErrNameEmpty), errors.Is(err, ErrNameTooLong), errors.Is(err, ErrNameCharacters):
		return refusal{http.StatusBadRequest, codeValidation, msgNameNotAccepted}
	default:
		return refusal{http.StatusInternalServerError, codeInternal, msgServer}
	}
}
