package rooms

import (
	"context"
	"crypto/sha256"
	"time"
)

// Role is a member's role in a room (REQ-R005).
type Role string

// The two roles of a room.
const (
	RoleCreator Role = "creator"
	RoleMember  Role = "member"
)

// EndReason says why a membership ended (REQ-R069).
type EndReason string

// The three ways a membership ends.
const (
	EndLeft        EndReason = "left"
	EndRemoved     EndReason = "removed"
	EndRoomDeleted EndReason = "room_deleted"
)

// Store runs the reads and writes of the room services. InTx runs fn in one
// transaction: it commits when fn returns nil and rolls back when fn returns an
// error, so a failed multi-step action changes nothing (REQ-R056). Reads run in
// InTx too, so one request reads one snapshot.
type Store interface {
	InTx(ctx context.Context, fn func(tx Tx) error) error
}

// Tx is the set of reads and writes inside one transaction. The PostgreSQL store
// implements it in a later step. The rules below are the storage rules that the
// services rely on:
//   - a deleted room (deleted_at set) is hidden from every read (REQ-R051);
//   - an ended membership is not active (REQ-R069);
//   - a membership of a soft-deleted account is not active (REQ-R074);
//   - at most one active membership per user and room (REQ-R077), and one creator row per room (ACCEPT-B9).
//
// Times are passed in by the services, from the application clock (ACCEPT-B10).
type Tx interface {
	// RoomByID returns a room that is not deleted. It returns ErrNotFound otherwise.
	RoomByID(ctx context.Context, roomID int64) (Room, error)
	// ActiveMembership returns the active membership of userID in roomID. It
	// returns ErrNotFound when the room is deleted, when the user has no active
	// membership, or when the user's account is soft-deleted.
	ActiveMembership(ctx context.Context, roomID, userID int64) (Membership, error)
	// ActiveMembers returns the active members of a room, with active accounts only (REQ-R010, REQ-R074).
	ActiveMembers(ctx context.Context, roomID int64) ([]MemberView, error)
	// CountActiveMembers returns the number of members that ActiveMembers returns (REQ-R025, REQ-R061).
	CountActiveMembers(ctx context.Context, roomID int64) (int, error)
	// CountActiveRooms returns the number of live rooms in which userID has an
	// active membership (REQ-R026).
	CountActiveRooms(ctx context.Context, userID int64) (int, error)
	// ListRooms returns the live rooms in which userID has an active membership,
	// with the user's role and the member count. The store sorts them as REQ-R061 says.
	ListRooms(ctx context.Context, userID int64) ([]RoomSummary, error)
	// ActiveInvitationExpiry returns the expiry time of the room's active link:
	// one that is not revoked and expires after now (REQ-R015). It returns
	// ErrNotFound when the room has no active link.
	ActiveInvitationExpiry(ctx context.Context, roomID int64, now time.Time) (time.Time, error)
	// InsertRoom stores a new room and returns it with its ID.
	InsertRoom(ctx context.Context, in NewRoom) (Room, error)
	// InsertMembership stores a new membership row (REQ-R077).
	InsertMembership(ctx context.Context, m Membership) error
	// RenameRoom sets the stored name of a live room.
	RenameRoom(ctx context.Context, roomID int64, name string) error
	// SetRoomDeleted marks a live room as deleted (REQ-R051). The row is kept (REQ-R070).
	SetRoomDeleted(ctx context.Context, roomID int64, at time.Time) error
	// RevokeInvitations revokes every link of the room that is not revoked yet.
	RevokeInvitations(ctx context.Context, roomID int64, at time.Time) error
	// EndMembership ends the active membership of userID in roomID (REQ-R069). It
	// returns ErrNotFound when there is no active membership.
	EndMembership(ctx context.Context, roomID, userID int64, at time.Time, reason EndReason) error
	// EndRoomMemberships ends every active membership of the room (REQ-R069).
	EndRoomMemberships(ctx context.Context, roomID int64, at time.Time, reason EndReason) error
	// InsertInvitation stores a new link (REQ-R049). The caller has already revoked the
	// room's other unrevoked links in this transaction, because the store allows one
	// unrevoked link per room (REQ-R015).
	InsertInvitation(ctx context.Context, inv Invitation) error
	// InvitationByHash returns the link whose token digest is hash, revoked or not. It
	// returns ErrNotFound when no link has that digest.
	InvitationByHash(ctx context.Context, hash [sha256.Size]byte) (Invitation, error)
	// RemovalTime returns the latest time at which the user's membership of the room
	// ended as removed (REQ-R031, REQ-R069). It returns ErrNotFound when the user has
	// no such membership.
	RemovalTime(ctx context.Context, roomID, userID int64) (time.Time, error)
}

// Room is a stored room.
type Room struct {
	ID            int64
	Name          string
	CreatorUserID int64
	CreatedAt     time.Time
}

// NewRoom is the input of InsertRoom. Name is already normalised (REQ-R075).
type NewRoom struct {
	Name          string
	CreatorUserID int64
	CreatedAt     time.Time
}

// Invitation is a stored invitation link. The store keeps the SHA-256 digest of the
// token, never the token (REQ-R049). Revoked is set when the link has a revoked time.
type Invitation struct {
	RoomID    int64
	TokenHash [sha256.Size]byte
	CreatedAt time.Time
	ExpiresAt time.Time
	Revoked   bool
}

// Membership is an active membership: a user's row in a room.
type Membership struct {
	RoomID   int64
	UserID   int64
	Role     Role
	JoinedAt time.Time
}

// MemberView is a member as the member list shows it (REQ-R010).
type MemberView struct {
	UserID  int64
	Login   string
	Name    string
	Surname string
	Role    Role
}

// RoomSummary is a room as the rooms list and the create, rename responses show it (REQ-R071).
type RoomSummary struct {
	ID          int64
	Name        string
	Role        Role
	MemberCount int
}

// InvitationStatus is the link status that the creator sees on the room page (REQ-R055).
// ExpiresAt is nil when there is no active link.
type InvitationStatus struct {
	Active    bool
	ExpiresAt *time.Time
}

// RoomPage is the room page (route R3, section 7.1). Invitation is nil for a
// member and set for the creator (ACCEPT-F6).
type RoomPage struct {
	ID         int64
	Name       string
	Role       Role
	Members    []MemberView
	Invitation *InvitationStatus
}
