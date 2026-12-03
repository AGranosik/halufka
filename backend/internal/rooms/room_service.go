package rooms

import (
	"context"
	"fmt"
	"time"
)

// MaxRoomsPerUser is the most rooms a user may be a member of: the rooms the user
// created and the rooms the user joined (REQ-R026).
const MaxRoomsPerUser = 20

// RoomService runs the room actions: create, list, the room page, rename and
// delete (REQ-R001, REQ-R009, REQ-R029 to REQ-R030, REQ-R051, REQ-R061, REQ-R062).
// The caller runs the Origin check and the session check first (REQ-R033).
type RoomService struct {
	store Store
	now   func() time.Time
	log   ActionLogger
}

// NewRoomService returns a RoomService that reads and writes through store and
// takes its times from now. WithActionLogger sets the logger of the successful actions.
func NewRoomService(store Store, now func() time.Time, opts ...Option) *RoomService {
	return &RoomService{store: store, now: now, log: newActionLogger(opts)}
}

// Create stores a new room with the user as its creator and only member. It
// refuses the name first (REQ-R033 step 5), then a user who is in MaxRoomsPerUser
// rooms (REQ-R026). The count is made without a lock, so two concurrent creates
// can both pass it (REQ-R057).
func (s *RoomService) Create(ctx context.Context, userID int64, name string) (RoomSummary, error) {
	clean, err := ValidateName(name)
	if err != nil {
		return RoomSummary{}, fmt.Errorf("creating room: %w", err)
	}
	var out RoomSummary
	err = s.store.InTx(ctx, func(tx Tx) error {
		n, err := tx.CountActiveRooms(ctx, userID)
		if err != nil {
			return err
		}
		if n >= MaxRoomsPerUser {
			return ErrRoomLimitReached
		}
		at := s.now()
		room, err := tx.InsertRoom(ctx, NewRoom{Name: clean, CreatorUserID: userID, CreatedAt: at})
		if err != nil {
			return err
		}
		if err := tx.InsertMembership(ctx, Membership{RoomID: room.ID, UserID: userID, Role: RoleCreator, JoinedAt: at}); err != nil {
			return err
		}
		out = RoomSummary{ID: room.ID, Name: room.Name, Role: RoleCreator, MemberCount: 1}
		return nil
	})
	if err != nil {
		return RoomSummary{}, fmt.Errorf("creating room: %w", err)
	}
	s.log.LogAction(ctx, ActionEntry{UserID: userID, Action: ActionCreateRoom, RoomID: out.ID, At: s.now()})
	return out, nil
}

// List returns the live rooms the user is a member of (REQ-R009). The store sorts
// them as REQ-R061 says.
func (s *RoomService) List(ctx context.Context, userID int64) ([]RoomSummary, error) {
	var out []RoomSummary
	err := s.store.InTx(ctx, func(tx Tx) error {
		var err error
		out, err = tx.ListRooms(ctx, userID)
		return err
	})
	if err != nil {
		return nil, fmt.Errorf("listing rooms: %w", err)
	}
	return out, nil
}

// Page returns the room page to a member (route R3). The member list has active
// members only (REQ-R010, REQ-R074). The invitation status is set for the creator
// only (REQ-R055). A user who is not an active member gets ErrNotFound.
func (s *RoomService) Page(ctx context.Context, userID, roomID int64) (RoomPage, error) {
	var out RoomPage
	err := s.store.InTx(ctx, func(tx Tx) error {
		m, err := tx.ActiveMembership(ctx, roomID, userID)
		if err != nil {
			return err
		}
		room, err := tx.RoomByID(ctx, roomID)
		if err != nil {
			return err
		}
		members, err := tx.ActiveMembers(ctx, roomID)
		if err != nil {
			return err
		}
		out = RoomPage{ID: room.ID, Name: room.Name, Role: m.Role, Members: members}
		if m.Role != RoleCreator {
			return nil
		}
		inv, err := invitationStatus(ctx, tx, roomID, s.now())
		if err != nil {
			return err
		}
		out.Invitation = &inv
		return nil
	})
	if err != nil {
		return RoomPage{}, fmt.Errorf("reading room: %w", err)
	}
	return out, nil
}

// Rename changes the name of the room (REQ-R029). Only the creator may rename. The
// checks run in the order of REQ-R033: the membership, the creator, then the name.
func (s *RoomService) Rename(ctx context.Context, userID, roomID int64, name string) (RoomSummary, error) {
	var out RoomSummary
	err := s.store.InTx(ctx, func(tx Tx) error {
		m, err := tx.ActiveMembership(ctx, roomID, userID)
		if err != nil {
			return err
		}
		if err := requireCreator(m); err != nil {
			return err
		}
		clean, err := ValidateName(name)
		if err != nil {
			return err
		}
		if err := tx.RenameRoom(ctx, roomID, clean); err != nil {
			return err
		}
		n, err := tx.CountActiveMembers(ctx, roomID)
		if err != nil {
			return err
		}
		out = RoomSummary{ID: roomID, Name: clean, Role: m.Role, MemberCount: n}
		return nil
	})
	if err != nil {
		return RoomSummary{}, fmt.Errorf("renaming room: %w", err)
	}
	s.log.LogAction(ctx, ActionEntry{UserID: userID, Action: ActionRenameRoom, RoomID: roomID, At: s.now()})
	return out, nil
}

// Delete deletes the room (REQ-R030, REQ-R051). Only the creator may delete. The
// room is hidden, its links are revoked and its memberships end as room_deleted,
// all in one transaction (REQ-R056). The rows are kept (REQ-R070). A serialization
// failure of the transaction runs the delete again, up to three attempts in all.
func (s *RoomService) Delete(ctx context.Context, userID, roomID int64) error {
	err := retryOnSerializationFailure(func() error {
		return s.store.InTx(ctx, func(tx Tx) error {
			m, err := tx.ActiveMembership(ctx, roomID, userID)
			if err != nil {
				return err
			}
			if err := requireCreator(m); err != nil {
				return err
			}
			at := s.now()
			if err := tx.SetRoomDeleted(ctx, roomID, at); err != nil {
				return err
			}
			if err := tx.RevokeInvitations(ctx, roomID, at); err != nil {
				return err
			}
			// The delete writes no event row, and sets no deleted_at on the events (REQ-E030).
			return tx.EndRoomMemberships(ctx, roomID, at, EndRoomDeleted)
		})
	})
	if err != nil {
		return fmt.Errorf("deleting room: %w", err)
	}
	s.log.LogAction(ctx, ActionEntry{UserID: userID, Action: ActionDeleteRoom, RoomID: roomID, At: s.now()})
	return nil
}
