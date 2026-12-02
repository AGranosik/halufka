package rooms

import (
	"errors"
	"net/http"
	"net/netip"
	"strconv"
	"time"
)

// Handlers of the invitation routes R10 (check) and R11 (join) (spec section 7.1,
// REQ-R033, REQ-R034). The guard has run the Origin check and the session check.
// The order for R10 is: the join limit (429), then the token form (400), then the
// link (404). R11 has no join limit: it keeps no failed-attempt count.

// tokenBody is the body of R10 and R11. The token comes from the URL fragment, which
// the browser does not send, so the page posts it here (REQ-R050).
type tokenBody struct {
	Token string `json:"token"`
}

// checkBody is the answer of R10: the room of a valid link, and whether the user is
// already a member (REQ-R002, REQ-R016).
type checkBody struct {
	RoomID   int64  `json:"roomId"`
	RoomName string `json:"roomName"`
	IsMember bool   `json:"isMember"`
}

// joinBody is the answer of R11. Joined is false when the user was already a member.
type joinBody struct {
	RoomID   int64  `json:"roomId"`
	RoomName string `json:"roomName"`
	Joined   bool   `json:"joined"`
}

// checkInvitation serves R10: POST /api/v1/invitations/check. A failure that counts
// (a link that cannot be used, REQ-R034) is recorded against the client address.
func (rt routes) checkInvitation(w http.ResponseWriter, r *http.Request) {
	uid, ok := userID(w, r)
	if !ok {
		return
	}
	ip, ok := rt.clientIP(w, r)
	if !ok {
		return
	}
	if !rt.admit(w, ip) {
		return
	}
	token, ok := readTokenBody(w, r)
	if !ok {
		return
	}
	out, err := rt.joins.Check(r.Context(), uid, token)
	if errors.Is(err, ErrInvitationNotValid) {
		rt.limit.RecordFailure(ip)
	}
	if err != nil {
		rt.fail(w, r, err)
		return
	}
	writeJSON(w, http.StatusOK, checkBody(out))
}

// joinInvitation serves R11: POST /api/v1/invitations/join.
func (rt routes) joinInvitation(w http.ResponseWriter, r *http.Request) {
	uid, ok := userID(w, r)
	if !ok {
		return
	}
	token, ok := readTokenBody(w, r)
	if !ok {
		return
	}
	out, err := rt.joins.Join(r.Context(), uid, token)
	if err != nil {
		rt.fail(w, r, err)
		return
	}
	writeJSON(w, http.StatusOK, joinBody(out))
}

// readTokenBody reads the token of R10 or R11. A body that cannot be read as a token
// object is refused with 400 validation_failed, and the join page shows the link as
// not valid (REQ-R076, REQ-R032). A missing token field gives an empty token, which
// the service classes as malformed. The decoder's error is never shown or logged.
func readTokenBody(w http.ResponseWriter, r *http.Request) (string, bool) {
	var in tokenBody
	if err := decodeBody(w, r, &in); err != nil {
		writeError(w, http.StatusBadRequest, codeValidation, msgLinkNotValid)
		return "", false
	}
	return in.Token, true
}

// clientIP returns the client address that the join limit counts. A missing address is
// a server fault: without it the attempt cannot be counted.
func (rt routes) clientIP(w http.ResponseWriter, r *http.Request) (netip.Addr, bool) {
	ip := rt.clientAddr(r)
	if !ip.IsValid() {
		rt.fail(w, r, errNoClientAddr)
		return netip.Addr{}, false
	}
	return ip, true
}

// admit reports whether the join limit lets an attempt from ip go on. When it does not,
// it writes 429 with Retry-After in whole seconds (REQ-R034), and the attempt is not
// counted.
func (rt routes) admit(w http.ResponseWriter, ip netip.Addr) bool {
	allowed, retryAfter := rt.limit.Check(ip)
	if allowed {
		return true
	}
	w.Header().Set("Retry-After", strconv.FormatInt(retryAfterSeconds(retryAfter), 10))
	writeError(w, http.StatusTooManyRequests, codeRateLimited, msgRateLimited)
	return false
}

// retryAfterSeconds rounds d up to whole seconds, and is at least one second.
func retryAfterSeconds(d time.Duration) int64 {
	secs := int64((d + time.Second - 1) / time.Second)
	return max(secs, 1)
}
