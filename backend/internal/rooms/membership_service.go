package rooms

import (
	"context"
	"fmt"
	"time"
)

// MembershipService runs the membership actions: a member leaves, and the creator
// removes a member (REQ-R027, REQ-R028, REQ-R031, REQ-R052, REQ-R072).
type MembershipService struct {
	store Store
	now   func() time.Time
	log   ActionLogger
}

// NewMembershipService returns a MembershipService that reads and writes through
// store and takes its times from now. WithActionLogger sets the logger of the
// successful actions.
func NewMembershipService(store Store, now func() time.Time, opts ...Option) *MembershipService {
	return &MembershipService{store: store, now: now, log: newActionLogger(opts)}
}

// Leave ends the user's membership of the room as left (REQ-R027). The creator
// cannot leave (REQ-R028), and gets ErrCreatorCannotLeave.
func (s *MembershipService) Leave(ctx context.Context, userID, roomID int64) error {
	err := s.store.InTx(ctx, func(tx Tx) error {
		m, err := tx.ActiveMembership(ctx, roomID, userID)
		if err != nil {
			return err
		}
		if m.Role == RoleCreator {
			return ErrCreatorCannotLeave
		}
		return tx.EndMembership(ctx, roomID, userID, s.now(), EndLeft)
	})
	if err != nil {
		return fmt.Errorf("leaving room: %w", err)
	}
	s.log.LogAction(ctx, ActionEntry{UserID: userID, Action: ActionLeaveRoom, RoomID: roomID, At: s.now()})
	return nil
}

// Remove ends the target's membership as removed, so that the target's access
// ends at once (REQ-R031, REQ-R052). Only the creator may remove a member. The
// creator cannot be removed (REQ-R072). The checks run in the order of REQ-R033:
// the caller's membership, the creator check, the target's active membership, and
// then the creator check on the target.
func (s *MembershipService) Remove(ctx context.Context, userID, roomID, targetUserID int64) error {
	err := s.store.InTx(ctx, func(tx Tx) error {
		caller, err := tx.ActiveMembership(ctx, roomID, userID)
		if err != nil {
			return err
		}
		if err := requireCreator(caller); err != nil {
			return err
		}
		target, err := tx.ActiveMembership(ctx, roomID, targetUserID)
		if err != nil {
			return err
		}
		if target.Role == RoleCreator {
			return ErrCannotRemoveCreator
		}
		return tx.EndMembership(ctx, roomID, targetUserID, s.now(), EndRemoved)
	})
	if err != nil {
		return fmt.Errorf("removing member: %w", err)
	}
	s.log.LogAction(ctx, ActionEntry{UserID: userID, Action: ActionRemoveMember, RoomID: roomID, TargetUserID: targetUserID, At: s.now()})
	return nil
}
