package httpapi

import (
	"crypto/rand"
	"log/slog"
	"net/http"
	"net/netip"
	"time"

	"github.com/AGranosik/halufka/backend/internal/rooms"
	"github.com/AGranosik/halufka/backend/internal/session"
)

// mountRooms registers the room routes R1 to R11 (spec section 7.1) on mux. It runs
// when RoomStore and Resolver are set. The Origin check is the one of the auth routes
// (requireSameOrigin, REQ-056), and the session guard answers refusals with the auth
// envelope. The join limit counts the same client address as the auth rate limit (REQ-R034).
func mountRooms(mux *http.ServeMux, d Deps, logger *slog.Logger) {
	if d.RoomStore == nil || d.Resolver == nil {
		return
	}
	if d.InvitationBaseURL == "" {
		panic("httpapi: the room routes need the invitation base address")
	}
	origin := func(next http.Handler) http.Handler {
		return requireSameOrigin(d.TrustedProxy, next)
	}
	guard := rooms.NewGuard(origin, session.NewGuard(d.Resolver, authRefuser{logger: logger}))
	actionLog := rooms.WithActionLogger(rooms.NewSlogActionLogger(logger))
	now := time.Now
	rooms.Mount(mux, guard, rooms.Deps{
		Rooms:       rooms.NewRoomService(d.RoomStore, now, actionLog),
		Members:     rooms.NewMembershipService(d.RoomStore, now, actionLog),
		Invitations: rooms.NewInvitationService(d.RoomStore, now, rand.Reader, d.InvitationBaseURL, actionLog),
		Joins:       rooms.NewJoinService(d.RoomStore, now, actionLog),
		JoinLimit:   d.JoinLimiter,
		ClientAddr: func(r *http.Request) netip.Addr {
			return clientIP(r, d.TrustedProxy)
		},
		Logger: logger,
	})
}
