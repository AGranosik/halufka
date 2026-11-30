package rooms

import (
	"context"
	"errors"
	"fmt"
	"io"
	"time"
)

// InvitationService runs the creator's invitation actions: create or replace a
// link, and revoke it (REQ-R006, REQ-R013 to REQ-R015, REQ-R058). The caller runs
// the Origin check and the session check first (REQ-R033).
type InvitationService struct {
	store       Store
	now         func() time.Time
	random      io.Reader
	baseAddress string
	log         ActionLogger
}

// NewInvitationService returns an InvitationService that reads and writes through
// store, takes its times from now, reads token bytes from random (crypto/rand in
// production), and builds links on baseAddress (REQ-R019). WithActionLogger sets the
// logger of the successful actions.
func NewInvitationService(store Store, now func() time.Time, random io.Reader, baseAddress string, opts ...Option) *InvitationService {
	return &InvitationService{store: store, now: now, random: random, baseAddress: baseAddress, log: newActionLogger(opts)}
}

// CreatedInvitation is the new link, as the creator gets it once (REQ-R055). URL is
// the base address, then '#', then the token (REQ-R050). The token is returned only
// here: the store keeps its digest.
type CreatedInvitation struct {
	URL       string
	ExpiresAt time.Time
}

// Create makes a new link for the room and revokes the room's previous unrevoked
// link (REQ-R014, REQ-R015). Only the creator may do this. The revoke and the insert
// run in one transaction (REQ-R056).
func (s *InvitationService) Create(ctx context.Context, userID, roomID int64) (CreatedInvitation, error) {
	var out CreatedInvitation
	err := s.store.InTx(ctx, func(tx Tx) error {
		if err := s.requireCreator(ctx, tx, userID, roomID); err != nil {
			return err
		}
		token, err := NewToken(s.random)
		if err != nil {
			return err
		}
		hash, err := TokenHash(token)
		if err != nil {
			return err
		}
		at := s.now()
		if err := tx.RevokeInvitations(ctx, roomID, at); err != nil {
			return err
		}
		inv := Invitation{RoomID: roomID, TokenHash: hash, CreatedAt: at, ExpiresAt: ExpiresAt(at)}
		if err := tx.InsertInvitation(ctx, inv); err != nil {
			return err
		}
		out = CreatedInvitation{URL: s.baseAddress + "#" + token, ExpiresAt: inv.ExpiresAt}
		return nil
	})
	if err != nil {
		return CreatedInvitation{}, fmt.Errorf("creating invitation: %w", err)
	}
	s.log.LogAction(ctx, ActionEntry{UserID: userID, Action: ActionCreateInvitation, RoomID: roomID, At: s.now()})
	return out, nil
}

// Revoke revokes the room's active link (REQ-R013, REQ-R058). When the room has no
// active link, nothing changes and no error is returned (REQ-R071), and no entry is
// logged (REQ-R035).
func (s *InvitationService) Revoke(ctx context.Context, userID, roomID int64) error {
	revoked := false
	err := s.store.InTx(ctx, func(tx Tx) error {
		if err := s.requireCreator(ctx, tx, userID, roomID); err != nil {
			return err
		}
		at := s.now()
		_, err := tx.ActiveInvitationExpiry(ctx, roomID, at)
		if errors.Is(err, ErrNotFound) {
			return nil
		}
		if err != nil {
			return err
		}
		if err := tx.RevokeInvitations(ctx, roomID, at); err != nil {
			return err
		}
		revoked = true
		return nil
	})
	if err != nil {
		return fmt.Errorf("revoking invitation: %w", err)
	}
	if revoked {
		s.log.LogAction(ctx, ActionEntry{UserID: userID, Action: ActionRevokeInvitation, RoomID: roomID, At: s.now()})
	}
	return nil
}

// requireCreator returns ErrNotFound unless userID is an active member of the room,
// and ErrNotCreator unless that membership is the creator's (REQ-R033 steps 3, 4).
func (s *InvitationService) requireCreator(ctx context.Context, tx Tx, userID, roomID int64) error {
	m, err := tx.ActiveMembership(ctx, roomID, userID)
	if err != nil {
		return err
	}
	return requireCreator(m)
}
