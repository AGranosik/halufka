package rooms

import (
	"context"
	"errors"
	"time"
)

// requireCreator returns ErrNotCreator unless m is the creator's membership
// (REQ-R033 step 4).
func requireCreator(m Membership) error {
	if m.Role != RoleCreator {
		return ErrNotCreator
	}
	return nil
}

// invitationStatus returns the creator's view of the room's link at now: whether
// a link is active and when it expires (REQ-R055). The link itself is never
// returned (REQ-R050).
func invitationStatus(ctx context.Context, tx Tx, roomID int64, now time.Time) (InvitationStatus, error) {
	expires, err := tx.ActiveInvitationExpiry(ctx, roomID, now)
	switch {
	case errors.Is(err, ErrNotFound):
		return InvitationStatus{}, nil
	case err != nil:
		return InvitationStatus{}, err
	}
	return InvitationStatus{Active: true, ExpiresAt: &expires}, nil
}
