package rooms

import "errors"

// Errors of the room services. The HTTP layer maps each one to its status and
// code (spec section 7.2). Name errors are in names.go.
var (
	// ErrNotFound is returned when the room does not exist or is deleted, when
	// the caller is not an active member, and when the target of a removal is
	// not an active member. It maps to 404 not_found (REQ-R033 step 3, REQ-R072).
	ErrNotFound = errors.New("rooms: not found")
	// ErrNotCreator is returned when a member who is not the creator tries a
	// creator-only action. It maps to 403 not_creator (REQ-R033 step 4).
	ErrNotCreator = errors.New("rooms: only the creator can do this")
	// ErrCreatorCannotLeave is returned when the creator tries to leave the room.
	// It maps to 409 creator_cannot_leave (REQ-R028).
	ErrCreatorCannotLeave = errors.New("rooms: the creator cannot leave the room")
	// ErrCannotRemoveCreator is returned when the creator tries to remove own
	// user ID. It maps to 409 cannot_remove_creator (REQ-R072).
	ErrCannotRemoveCreator = errors.New("rooms: the creator cannot be removed")
	// ErrRoomLimitReached is returned when a create or a join would make the
	// user's 21st room. It maps to 409 room_limit_reached (REQ-R026).
	ErrRoomLimitReached = errors.New("rooms: the user is in the maximum number of rooms")
	// ErrInvitationNotValid is returned when a link cannot be used: a dead link
	// (deleted room, expired, revoked or replaced), a refusal of a removed member, or
	// a well-formed token that matches no link. It maps to 404 invitation_not_valid
	// (REQ-R031, REQ-R032, REQ-R076).
	ErrInvitationNotValid = errors.New("rooms: invitation link is not valid")
	// ErrAlreadyActiveMember is returned by the store when an insert would add a second active
	// membership of one user in one room (REQ-R077), the unique index of the active rows.
	ErrAlreadyActiveMember = errors.New("rooms: the user is already an active member of the room")
	// ErrRoomFull is returned when a join would make the room's 51st member. It maps
	// to 409 room_full (REQ-R025).
	ErrRoomFull = errors.New("rooms: the room is full")
)
