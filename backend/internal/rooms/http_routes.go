package rooms

import (
	"context"
	"log/slog"
	"net/http"
	"net/netip"
	"time"
)

// RoomActions are the room actions of routes R1 to R5. *RoomService satisfies it.
type RoomActions interface {
	Create(ctx context.Context, userID int64, name string) (RoomSummary, error)
	List(ctx context.Context, userID int64) ([]RoomSummary, error)
	Page(ctx context.Context, userID, roomID int64) (RoomPage, error)
	Rename(ctx context.Context, userID, roomID int64, name string) (RoomSummary, error)
	Delete(ctx context.Context, userID, roomID int64) error
}

// MembershipActions are the membership actions of routes R6 and R7. *MembershipService
// satisfies it.
type MembershipActions interface {
	Leave(ctx context.Context, userID, roomID int64) error
	Remove(ctx context.Context, userID, roomID, targetUserID int64) error
}

// InvitationActions are the link actions of routes R8 and R9. *InvitationService
// satisfies it.
type InvitationActions interface {
	Create(ctx context.Context, userID, roomID int64) (CreatedInvitation, error)
	Revoke(ctx context.Context, userID, roomID int64) error
}

// JoinActions are the invitation check of route R10 and the join of route R11.
// *JoinService satisfies it.
type JoinActions interface {
	Check(ctx context.Context, userID int64, token string) (LinkRoom, error)
	Join(ctx context.Context, userID int64, token string) (JoinResult, error)
}

// JoinLimiter counts the failed invitation checks of each client address (REQ-R034).
// *MemoryJoinLimiter satisfies it.
type JoinLimiter interface {
	// Check reports whether an attempt from ip may go on. When it may not, retryAfter
	// is the time until the limit lifts. Check counts nothing.
	Check(ip netip.Addr) (allowed bool, retryAfter time.Duration)
	// RecordFailure counts one failed attempt from ip.
	RecordFailure(ip netip.Addr)
}

var (
	_ RoomActions       = (*RoomService)(nil)
	_ MembershipActions = (*MembershipService)(nil)
	_ InvitationActions = (*InvitationService)(nil)
	_ JoinActions       = (*JoinService)(nil)
	_ JoinLimiter       = (*MemoryJoinLimiter)(nil)
)

// Deps are the collaborators of the room routes. Every service and the join limit
// are required; Logger may be nil.
type Deps struct {
	Rooms       RoomActions
	Members     MembershipActions
	Invitations InvitationActions
	Joins       JoinActions
	JoinLimit   JoinLimiter
	// ClientAddr returns the client address that the join limit counts (REQ-R034).
	// The router passes the address that the auth rate limit uses, so both count the
	// same client.
	ClientAddr func(*http.Request) netip.Addr
	// Logger receives the unexpected failures. Nil means a logger that drops every line.
	Logger *slog.Logger
}

// routes holds the collaborators of the room handlers.
type routes struct {
	rooms       RoomActions
	members     MembershipActions
	invitations InvitationActions
	joins       JoinActions
	limit       JoinLimiter
	clientAddr  func(*http.Request) netip.Addr
	logger      *slog.Logger
}

// Mount registers the room routes R1 to R11 (spec section 7.1) on mux. The
// data-changing routes and the invitation routes R10 and R11 run the Origin check
// and then the session check (REQ-R033, REQ-R048). The read routes R2 and R3 run the
// session check only. Mount panics when a required collaborator is nil, because
// that is a wiring error, and it is found at start rather than at a request.
func Mount(mux *http.ServeMux, g Guard, d Deps) {
	switch {
	case d.Rooms == nil, d.Members == nil, d.Invitations == nil, d.Joins == nil:
		panic("rooms: Mount needs the room, membership, invitation and join services")
	case d.JoinLimit == nil:
		panic("rooms: Mount needs the join limit")
	case d.ClientAddr == nil:
		panic("rooms: Mount needs the client address function")
	}
	logger := d.Logger
	if logger == nil {
		logger = slog.New(slog.DiscardHandler)
	}
	rt := routes{
		rooms:       d.Rooms,
		members:     d.Members,
		invitations: d.Invitations,
		joins:       d.Joins,
		limit:       d.JoinLimit,
		clientAddr:  d.ClientAddr,
		logger:      logger,
	}

	mux.Handle("GET /api/v1/rooms", g.RequireSession(http.HandlerFunc(rt.listRooms)))
	mux.Handle("POST /api/v1/rooms", g.RequireOriginAndSession(http.HandlerFunc(rt.createRoom)))
	mux.HandleFunc("/api/v1/rooms", methodNotAllowed("GET, POST"))

	mux.Handle("GET /api/v1/rooms/{id}", g.RequireSession(http.HandlerFunc(rt.roomPage)))
	mux.Handle("PATCH /api/v1/rooms/{id}", g.RequireOriginAndSession(http.HandlerFunc(rt.renameRoom)))
	mux.Handle("DELETE /api/v1/rooms/{id}", g.RequireOriginAndSession(http.HandlerFunc(rt.deleteRoom)))
	mux.HandleFunc("/api/v1/rooms/{id}", methodNotAllowed("GET, PATCH, DELETE"))

	mux.Handle("POST /api/v1/rooms/{id}/leave", g.RequireOriginAndSession(http.HandlerFunc(rt.leaveRoom)))
	mux.HandleFunc("/api/v1/rooms/{id}/leave", methodNotAllowed("POST"))

	mux.Handle("DELETE /api/v1/rooms/{id}/members/{userId}", g.RequireOriginAndSession(http.HandlerFunc(rt.removeMember)))
	mux.HandleFunc("/api/v1/rooms/{id}/members/{userId}", methodNotAllowed("DELETE"))

	mux.Handle("PUT /api/v1/rooms/{id}/invitation", g.RequireOriginAndSession(http.HandlerFunc(rt.createInvitation)))
	mux.Handle("DELETE /api/v1/rooms/{id}/invitation", g.RequireOriginAndSession(http.HandlerFunc(rt.revokeInvitation)))
	mux.HandleFunc("/api/v1/rooms/{id}/invitation", methodNotAllowed("PUT, DELETE"))

	mux.Handle("POST /api/v1/invitations/check", g.RequireOriginAndSession(http.HandlerFunc(rt.checkInvitation)))
	mux.HandleFunc("/api/v1/invitations/check", methodNotAllowed("POST"))
	mux.Handle("POST /api/v1/invitations/join", g.RequireOriginAndSession(http.HandlerFunc(rt.joinInvitation)))
	mux.HandleFunc("/api/v1/invitations/join", methodNotAllowed("POST"))
}
