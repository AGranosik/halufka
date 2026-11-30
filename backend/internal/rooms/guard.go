package rooms

import (
	"net/http"

	"github.com/AGranosik/halufka/backend/internal/session"
)

// Middleware wraps a handler with one refusal check. The router passes the
// Origin check of auth (REQ-056) as a Middleware. That check is unexported in
// httpapi, and httpapi will import this package for the room handlers, so this
// package cannot import it back.
type Middleware func(http.Handler) http.Handler

// Guard puts the refusals of the room routes in front of their handlers, in
// the order of REQ-R033: the Origin check, then the session. The checks that
// come later, such as the rate limit of R10 and the room checks, run inside
// the handler.
type Guard struct {
	origin   Middleware
	sessions session.Guard
}

// NewGuard returns a guard that runs origin, then checks sessions. origin must
// not be nil. A nil Origin check would let data-changing requests through
// unchecked, so NewGuard panics when the routes are wired rather than at
// request time.
func NewGuard(origin Middleware, sessions session.Guard) Guard {
	if origin == nil {
		panic("rooms: NewGuard needs an Origin check")
	}
	return Guard{origin: origin, sessions: sessions}
}

// RequireSession passes a request on when it carries a valid session (REQ-R048),
// and refuses it with the session guard's answer otherwise. It serves the read
// routes R2 and R3, which need no Origin check (REQ-R033).
func (g Guard) RequireSession(next http.Handler) http.Handler {
	return g.sessions.RequireUser(next)
}

// RequireOriginAndSession passes a request on when its Origin is allowed and it
// carries a valid session. The Origin check runs first, so a refused request
// never reaches the session check (REQ-R033). It serves the data-changing
// routes R1 and R4 to R9, and the invitation routes R10 and R11.
func (g Guard) RequireOriginAndSession(next http.Handler) http.Handler {
	return g.origin(g.sessions.RequireUser(next))
}
