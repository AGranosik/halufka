package rooms

import (
	"context"
	"errors"
	"fmt"
	"time"
)

// MaxMembersPerRoom is the most active members a room may hold, counting the
// creator (REQ-R025).
const MaxMembersPerRoom = 50

// JoinService runs the invitation check (route R10) and the join (route R11)
// (REQ-R002, REQ-R007, REQ-R016, REQ-R017, REQ-R025, REQ-R026, REQ-R031, REQ-R032,
// REQ-R076). The caller runs the Origin check, the session check and, for the check,
// the join rate limit first (REQ-R033, REQ-R034).
type JoinService struct {
	store Store
	now   func() time.Time
	log   ActionLogger
}

// NewJoinService returns a JoinService that reads and writes through store and takes
// its times from now. WithActionLogger sets the logger of the joins that add a member.
func NewJoinService(store Store, now func() time.Time, opts ...Option) *JoinService {
	return &JoinService{store: store, now: now, log: newActionLogger(opts)}
}

// LinkRoom is the room of a valid link, as the check (route R10) shows it. IsMember
// is true when the user is already an active member.
type LinkRoom struct {
	RoomID   int64
	RoomName string
	IsMember bool
}

// JoinResult is the outcome of a join (route R11). Joined is false when the user was
// already a member, and then nothing changed (REQ-R016).
type JoinResult struct {
	RoomID   int64
	RoomName string
	Joined   bool
}

// Check reports the room of a valid link to the user, and whether the user is already
// a member. It changes nothing (route R10). A malformed token gets ErrMalformedToken,
// and a link that cannot be used gets ErrInvitationNotValid (REQ-R032, REQ-R076).
func (s *JoinService) Check(ctx context.Context, userID int64, token string) (LinkRoom, error) {
	var out LinkRoom
	err := s.store.InTx(ctx, func(tx Tx) error {
		target, err := s.resolveLink(ctx, tx, userID, token)
		if err != nil {
			return err
		}
		out = LinkRoom{RoomID: target.room.ID, RoomName: target.room.Name, IsMember: target.isMember}
		return nil
	})
	if err != nil {
		return LinkRoom{}, fmt.Errorf("checking invitation: %w", err)
	}
	return out, nil
}

// Join adds the user to the link's room as a member (route R11). A user who is already
// a member gets Joined false and no change (REQ-R016). A join that would make the
// room's 51st member gets ErrRoomFull, and one that would make the user's 21st room
// gets ErrRoomLimitReached (REQ-R025, REQ-R026). Both counts are read without a lock
// (REQ-R057). When a concurrent join by the same user adds the row first, the insert
// hits the active-row unique index (ErrAlreadyActiveMember); that is the same no-change
// answer, with no error and no log line (REQ-R016, REQ-R077).
func (s *JoinService) Join(ctx context.Context, userID int64, token string) (JoinResult, error) {
	var out JoinResult
	err := s.store.InTx(ctx, func(tx Tx) error {
		target, err := s.resolveLink(ctx, tx, userID, token)
		if err != nil {
			return err
		}
		out = JoinResult{RoomID: target.room.ID, RoomName: target.room.Name}
		if target.isMember {
			return nil
		}
		if err := checkSeatAndRoomCaps(ctx, tx, userID, target.room.ID); err != nil {
			return err
		}
		at := s.now()
		if err := tx.InsertMembership(ctx, Membership{RoomID: target.room.ID, UserID: userID, Role: RoleMember, JoinedAt: at}); err != nil {
			return err
		}
		out.Joined = true
		return nil
	})
	switch {
	case errors.Is(err, ErrAlreadyActiveMember):
		// The transaction rolled back, and its only write was the insert that lost. out
		// still has the room and Joined false.
		return out, nil
	case err != nil:
		return JoinResult{}, fmt.Errorf("joining room: %w", err)
	}
	if out.Joined {
		s.log.LogAction(ctx, ActionEntry{UserID: userID, Action: ActionJoinRoom, RoomID: out.RoomID, At: s.now()})
	}
	return out, nil
}

// linkTarget is the room of a usable link, and the user's standing in that room.
type linkTarget struct {
	room     Room
	isMember bool
}

// resolveLink returns the room of the token's link when the link can be used by the
// user. The checks run in the order of REQ-R033: the token form (ErrMalformedToken),
// then the link itself: it exists, it is not revoked, it has not expired, its room is
// live, and the user was not removed from the room after the link was created
// (ErrInvitationNotValid; REQ-R031, REQ-R032, REQ-R076).
func (s *JoinService) resolveLink(ctx context.Context, tx Tx, userID int64, token string) (linkTarget, error) {
	hash, err := TokenHash(token)
	if err != nil {
		return linkTarget{}, fmt.Errorf("reading token: %w", err)
	}
	inv, err := tx.InvitationByHash(ctx, hash)
	if errors.Is(err, ErrNotFound) {
		return linkTarget{}, ErrInvitationNotValid
	}
	if err != nil {
		return linkTarget{}, err
	}
	if inv.Revoked || !s.now().Before(inv.ExpiresAt) {
		return linkTarget{}, ErrInvitationNotValid
	}
	room, err := tx.RoomByID(ctx, inv.RoomID)
	if errors.Is(err, ErrNotFound) {
		return linkTarget{}, ErrInvitationNotValid
	}
	if err != nil {
		return linkTarget{}, err
	}
	refused, err := removedAfterLink(ctx, tx, inv, userID)
	if err != nil {
		return linkTarget{}, err
	}
	if refused {
		return linkTarget{}, ErrInvitationNotValid
	}
	isMember, err := isActiveMember(ctx, tx, room.ID, userID)
	if err != nil {
		return linkTarget{}, err
	}
	return linkTarget{room: room, isMember: isMember}, nil
}

// removedAfterLink reports whether the user was removed from the link's room after
// the link was created. Such a link is refused to the user (REQ-R031, section 6).
func removedAfterLink(ctx context.Context, tx Tx, inv Invitation, userID int64) (bool, error) {
	removedAt, err := tx.RemovalTime(ctx, inv.RoomID, userID)
	if errors.Is(err, ErrNotFound) {
		return false, nil
	}
	if err != nil {
		return false, err
	}
	return inv.CreatedAt.Before(removedAt), nil
}

// isActiveMember reports whether the user has an active membership of the room.
func isActiveMember(ctx context.Context, tx Tx, roomID, userID int64) (bool, error) {
	_, err := tx.ActiveMembership(ctx, roomID, userID)
	if errors.Is(err, ErrNotFound) {
		return false, nil
	}
	if err != nil {
		return false, err
	}
	return true, nil
}

// checkSeatAndRoomCaps refuses a join that would make the room's 51st member (room_full,
// checked first, REQ-R079) or the user's 21st room (room_limit_reached). The counts are
// read without a lock (REQ-R057).
func checkSeatAndRoomCaps(ctx context.Context, tx Tx, userID, roomID int64) error {
	members, err := tx.CountActiveMembers(ctx, roomID)
	if err != nil {
		return err
	}
	if members >= MaxMembersPerRoom {
		return ErrRoomFull
	}
	roomCount, err := tx.CountActiveRooms(ctx, userID)
	if err != nil {
		return err
	}
	if roomCount >= MaxRoomsPerUser {
		return ErrRoomLimitReached
	}
	return nil
}
