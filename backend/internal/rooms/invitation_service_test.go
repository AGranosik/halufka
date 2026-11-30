package rooms_test

import (
	"bytes"
	"crypto/sha256"
	"encoding/base64"
	"errors"
	"io"
	"reflect"
	"testing"
	"testing/iotest"
	"time"

	"github.com/AGranosik/halufka/backend/internal/rooms"
)

// testBaseAddress is the configured base address of the invitation links (REQ-R019).
const testBaseAddress = "https://localhost:3443"

// tokenSource returns a random source that yields one token per fill byte, in order (REQ-R049).
func tokenSource(fills ...byte) io.Reader {
	readers := make([]io.Reader, 0, len(fills))
	for _, f := range fills {
		readers = append(readers, bytes.NewReader(bytes.Repeat([]byte{f}, rooms.TokenBytes)))
	}
	return io.MultiReader(readers...)
}

// newTestToken returns the token that tokenSource yields for fill.
func newTestToken(t *testing.T, fill byte) string {
	t.Helper()
	token, err := rooms.NewToken(bytes.NewReader(bytes.Repeat([]byte{fill}, rooms.TokenBytes)))
	if err != nil {
		t.Fatalf("NewToken: %v", err)
	}
	return token
}

// hashOf returns the SHA-256 of the 32 bytes behind token. It decodes and hashes here,
// without the package's own helpers, so that the tests check the stored digest independently.
func hashOf(t *testing.T, token string) [sha256.Size]byte {
	t.Helper()
	raw, err := base64.RawURLEncoding.DecodeString(token)
	if err != nil {
		t.Fatalf("decoding token: %v", err)
	}
	return sha256.Sum256(raw)
}

// newInvitationService returns an InvitationService on store, with the application clock set to at.
func newInvitationService(store *fakeStore, at time.Time, random io.Reader) *rooms.InvitationService {
	clock := &fakeClock{now: at}
	return rooms.NewInvitationService(store, clock.Now, random, testBaseAddress)
}

func TestInvitationServiceCreate(t *testing.T) {
	t.Parallel()

	t.Run("the creator gets a link: base address, '#' and the token, expiring 7 days later (REQ-R011, REQ-R014, REQ-R050)", func(t *testing.T) {
		t.Parallel()
		store := newFakeStore()
		trip := store.seedRoom("Trip", userAlice)

		created, err := newInvitationService(store, testNow, tokenSource(0x11)).Create(t.Context(), userAlice, trip)
		if err != nil {
			t.Fatalf("Create: unexpected error: %v", err)
		}
		token := newTestToken(t, 0x11)
		if want := testBaseAddress + "#" + token; created.URL != want {
			t.Fatalf("URL = %q, want %q", created.URL, want)
		}
		if want := testNow.Add(7 * 24 * time.Hour); !created.ExpiresAt.Equal(want) {
			t.Fatalf("ExpiresAt = %v, want %v", created.ExpiresAt, want)
		}
		link, ok := store.unrevokedLink(trip)
		if !ok {
			t.Fatal("no active link is stored after Create")
		}
		if link.hash != hashOf(t, token) {
			t.Fatal("stored digest is not the SHA-256 of the token (REQ-R049)")
		}
		if !link.createdAt.Equal(testNow) || !link.expiresAt.Equal(created.ExpiresAt) {
			t.Fatalf("stored times = created %v expires %v, want created %v expires %v",
				link.createdAt, link.expiresAt, testNow, created.ExpiresAt)
		}
	})

	t.Run("a new link replaces the room's earlier active link: the earlier one is revoked (REQ-R015)", func(t *testing.T) {
		t.Parallel()
		store := newFakeStore()
		trip := store.seedRoom("Trip", userAlice)
		store.seedLink(trip, hashOf(t, newTestToken(t, 0x22)), testNow.Add(-time.Hour), false)

		if _, err := newInvitationService(store, testNow, tokenSource(0x33)).Create(t.Context(), userAlice, trip); err != nil {
			t.Fatalf("Create: unexpected error: %v", err)
		}
		if n := store.unrevokedLinks(trip); n != 1 {
			t.Fatalf("unrevoked links = %d, want 1 (REQ-R015)", n)
		}
		link, _ := store.unrevokedLink(trip)
		if link.hash != hashOf(t, newTestToken(t, 0x33)) {
			t.Fatal("the one unrevoked link is not the new link")
		}
	})

	t.Run("an expired earlier link is revoked too, so the room keeps one unrevoked link", func(t *testing.T) {
		t.Parallel()
		store := newFakeStore()
		trip := store.seedRoom("Trip", userAlice)
		store.seedLink(trip, hashOf(t, newTestToken(t, 0x22)), testNow.Add(-8*24*time.Hour), false)

		if _, err := newInvitationService(store, testNow, tokenSource(0x33)).Create(t.Context(), userAlice, trip); err != nil {
			t.Fatalf("Create: unexpected error: %v", err)
		}
		if n := store.unrevokedLinks(trip); n != 1 {
			t.Fatalf("unrevoked links = %d, want 1", n)
		}
	})

	t.Run("a member who is not the creator gets not_creator and nothing changes (REQ-R006)", func(t *testing.T) {
		t.Parallel()
		store := newFakeStore()
		trip := store.seedRoom("Trip", userAlice)
		store.seedMember(trip, userBob)
		before := store.snapshot()

		_, err := newInvitationService(store, testNow, tokenSource(0x11)).Create(t.Context(), userBob, trip)
		if !errors.Is(err, rooms.ErrNotCreator) {
			t.Fatalf("Create by a member error = %v, want ErrNotCreator", err)
		}
		if !reflect.DeepEqual(store.snapshot(), before) {
			t.Fatal("a refused create changed the stored data")
		}
	})

	t.Run("a non-member gets not_found and nothing changes (REQ-R033 step 3)", func(t *testing.T) {
		t.Parallel()
		store := newFakeStore()
		trip := store.seedRoom("Trip", userAlice)
		before := store.snapshot()

		_, err := newInvitationService(store, testNow, tokenSource(0x11)).Create(t.Context(), userDave, trip)
		if !errors.Is(err, rooms.ErrNotFound) {
			t.Fatalf("Create by a non-member error = %v, want ErrNotFound", err)
		}
		if !reflect.DeepEqual(store.snapshot(), before) {
			t.Fatal("a refused create changed the stored data")
		}
	})

	t.Run("a deleted room gets not_found", func(t *testing.T) {
		t.Parallel()
		store := newFakeStore()
		trip := store.seedRoom("Trip", userAlice)
		store.markDeleted(trip)

		_, err := newInvitationService(store, testNow, tokenSource(0x11)).Create(t.Context(), userAlice, trip)
		if !errors.Is(err, rooms.ErrNotFound) {
			t.Fatalf("Create in a deleted room error = %v, want ErrNotFound", err)
		}
	})

	t.Run("a failed write changes nothing: the earlier link stays active (REQ-R056)", func(t *testing.T) {
		t.Parallel()
		store := newFakeStore()
		trip := store.seedRoom("Trip", userAlice)
		store.seedLink(trip, hashOf(t, newTestToken(t, 0x22)), testNow.Add(-time.Hour), false)
		store.fault("InsertInvitation", errBoom)
		before := store.snapshot()

		_, err := newInvitationService(store, testNow, tokenSource(0x33)).Create(t.Context(), userAlice, trip)
		if !errors.Is(err, errBoom) {
			t.Fatalf("Create error = %v, want the write failure", err)
		}
		if !reflect.DeepEqual(store.snapshot(), before) {
			t.Fatal("a failed create changed the stored data")
		}
	})

	t.Run("a failed random source changes nothing", func(t *testing.T) {
		t.Parallel()
		store := newFakeStore()
		trip := store.seedRoom("Trip", userAlice)
		before := store.snapshot()

		_, err := newInvitationService(store, testNow, iotest.ErrReader(errBoom)).Create(t.Context(), userAlice, trip)
		if !errors.Is(err, errBoom) {
			t.Fatalf("Create error = %v, want the random source failure", err)
		}
		if !reflect.DeepEqual(store.snapshot(), before) {
			t.Fatal("a failed create changed the stored data")
		}
	})
}

func TestInvitationServiceRevoke(t *testing.T) {
	t.Parallel()

	t.Run("the creator revokes the active link: no link stays active (REQ-R013, REQ-R058)", func(t *testing.T) {
		t.Parallel()
		store := newFakeStore()
		trip := store.seedRoom("Trip", userAlice)
		store.seedLink(trip, hashOf(t, newTestToken(t, 0x22)), testNow.Add(-time.Hour), false)

		if err := newInvitationService(store, testNow, nil).Revoke(t.Context(), userAlice, trip); err != nil {
			t.Fatalf("Revoke: unexpected error: %v", err)
		}
		if n := store.unrevokedLinks(trip); n != 0 {
			t.Fatalf("unrevoked links after Revoke = %d, want 0", n)
		}
		page, err := newRoomService(store).Page(t.Context(), userAlice, trip)
		if err != nil {
			t.Fatalf("Page: unexpected error: %v", err)
		}
		if page.Invitation == nil || page.Invitation.Active {
			t.Fatalf("invitation status after revoke = %+v, want no active link", page.Invitation)
		}
	})

	t.Run("revoking when the room has no active link changes nothing (REQ-R071)", func(t *testing.T) {
		t.Parallel()
		store := newFakeStore()
		trip := store.seedRoom("Trip", userAlice)
		before := store.snapshot()

		if err := newInvitationService(store, testNow, nil).Revoke(t.Context(), userAlice, trip); err != nil {
			t.Fatalf("Revoke with no link: unexpected error: %v", err)
		}
		if !reflect.DeepEqual(store.snapshot(), before) {
			t.Fatal("revoke with no active link changed the stored data")
		}
	})

	t.Run("an expired link is not active, so revoking leaves it as it is", func(t *testing.T) {
		t.Parallel()
		store := newFakeStore()
		trip := store.seedRoom("Trip", userAlice)
		store.seedLink(trip, hashOf(t, newTestToken(t, 0x22)), testNow.Add(-8*24*time.Hour), false)
		before := store.snapshot()

		if err := newInvitationService(store, testNow, nil).Revoke(t.Context(), userAlice, trip); err != nil {
			t.Fatalf("Revoke: unexpected error: %v", err)
		}
		if !reflect.DeepEqual(store.snapshot(), before) {
			t.Fatal("revoke of an expired link changed the stored data")
		}
	})

	t.Run("a member who is not the creator gets not_creator and the link stays active (REQ-R013)", func(t *testing.T) {
		t.Parallel()
		store := newFakeStore()
		trip := store.seedRoom("Trip", userAlice)
		store.seedMember(trip, userBob)
		store.seedLink(trip, hashOf(t, newTestToken(t, 0x22)), testNow.Add(-time.Hour), false)
		before := store.snapshot()

		err := newInvitationService(store, testNow, nil).Revoke(t.Context(), userBob, trip)
		if !errors.Is(err, rooms.ErrNotCreator) {
			t.Fatalf("Revoke by a member error = %v, want ErrNotCreator", err)
		}
		if !reflect.DeepEqual(store.snapshot(), before) {
			t.Fatal("a refused revoke changed the stored data")
		}
	})

	t.Run("a non-member gets not_found", func(t *testing.T) {
		t.Parallel()
		store := newFakeStore()
		trip := store.seedRoom("Trip", userAlice)

		err := newInvitationService(store, testNow, nil).Revoke(t.Context(), userDave, trip)
		if !errors.Is(err, rooms.ErrNotFound) {
			t.Fatalf("Revoke by a non-member error = %v, want ErrNotFound", err)
		}
	})

	t.Run("a failed write changes nothing (REQ-R056)", func(t *testing.T) {
		t.Parallel()
		store := newFakeStore()
		trip := store.seedRoom("Trip", userAlice)
		store.seedLink(trip, hashOf(t, newTestToken(t, 0x22)), testNow.Add(-time.Hour), false)
		store.fault("RevokeInvitations", errBoom)
		before := store.snapshot()

		err := newInvitationService(store, testNow, nil).Revoke(t.Context(), userAlice, trip)
		if !errors.Is(err, errBoom) {
			t.Fatalf("Revoke error = %v, want the write failure", err)
		}
		if !reflect.DeepEqual(store.snapshot(), before) {
			t.Fatal("a failed revoke changed the stored data")
		}
	})
}
