package session

import (
	"crypto/sha256"
	"encoding/base64"
	"errors"
	"testing"
	"time"
)

// refTime is a whole-second instant, so every lifetime boundary is exact.
func refTime() time.Time {
	return time.Date(2026, time.November, 1, 12, 0, 0, 0, time.UTC)
}

const day = 24 * time.Hour

func TestUsable(t *testing.T) {
	t.Parallel()
	now := refTime()
	tests := []struct {
		name string
		st   state
		at   time.Time
		want bool
	}{
		{
			name: "just created",
			st:   state{CreatedAt: now, LastSeenAt: now, UserActive: true},
			at:   now,
			want: true,
		},
		{
			name: "idle one nanosecond before 7 days",
			st:   state{CreatedAt: now, LastSeenAt: now, UserActive: true},
			at:   now.Add(IdleTimeout - time.Nanosecond),
			want: true,
		},
		{
			name: "idle exactly 7 days is expired",
			st:   state{CreatedAt: now, LastSeenAt: now, UserActive: true},
			at:   now.Add(IdleTimeout),
			want: false,
		},
		{
			name: "absolute one nanosecond before 30 days, touched a day earlier",
			st:   state{CreatedAt: now, LastSeenAt: now.Add(29 * day), UserActive: true},
			at:   now.Add(AbsoluteLifetime - time.Nanosecond),
			want: true,
		},
		{
			name: "absolute exactly 30 days is expired even though just used",
			st:   state{CreatedAt: now, LastSeenAt: now.Add(30*day - time.Second), UserActive: true},
			at:   now.Add(AbsoluteLifetime),
			want: false,
		},
		{
			name: "deleted user is refused while the times are fresh",
			st:   state{CreatedAt: now, LastSeenAt: now, UserActive: false},
			at:   now,
			want: false,
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			if got := usable(tt.st, tt.at); got != tt.want {
				t.Fatalf("usable = %v, want %v", got, tt.want)
			}
		})
	}
}

// A session touched every six days stays idle-valid, so only the 30-day
// absolute limit can end it (REQ-033).
func TestUsableAbsoluteLimitEndsActiveSession(t *testing.T) {
	t.Parallel()
	created := refTime()
	lastSeen := created
	for step := 6; step <= 24; step += 6 {
		at := created.Add(time.Duration(step) * day)
		if !usable(state{CreatedAt: created, LastSeenAt: lastSeen, UserActive: true}, at) {
			t.Fatalf("day %d: session refused while within both limits", step)
		}
		lastSeen = at
	}
	at := created.Add(AbsoluteLifetime)
	if usable(state{CreatedAt: created, LastSeenAt: lastSeen, UserActive: true}, at) {
		t.Fatal("day 30: session still accepted after the absolute lifetime")
	}
}

func TestNewTokenIsRandomBase64OfThirtyTwoBytes(t *testing.T) {
	t.Parallel()
	seen := make(map[string]bool)
	for range 50 {
		tok, raw, err := newToken()
		if err != nil {
			t.Fatalf("newToken: %v", err)
		}
		if len(raw) != 32 {
			t.Fatalf("token has %d bytes, want 32", len(raw))
		}
		if decoded, err := base64.RawURLEncoding.DecodeString(tok); err != nil || string(decoded) != string(raw) {
			t.Fatalf("token %q does not encode its raw bytes: %v", tok, err)
		}
		if seen[tok] {
			t.Fatalf("token %q repeated", tok)
		}
		seen[tok] = true
	}
}

func TestTokenDigest(t *testing.T) {
	t.Parallel()
	raw := make([]byte, 32)
	for i := range raw {
		raw[i] = byte(i)
	}
	valid := base64.RawURLEncoding.EncodeToString(raw)
	want := sha256.Sum256(raw)

	t.Run("valid token digests to sha256 of its bytes", func(t *testing.T) {
		t.Parallel()
		got, err := tokenDigest(valid)
		if err != nil {
			t.Fatalf("tokenDigest: %v", err)
		}
		if string(got) != string(want[:]) {
			t.Fatalf("digest = %x, want %x", got, want)
		}
	})

	malformed := []struct {
		name  string
		token string
	}{
		{name: "empty", token: ""},
		{name: "not base64", token: "!!!not-base64!!!"},
		{name: "padded standard base64", token: base64.URLEncoding.EncodeToString(raw)},
		{name: "31 bytes", token: base64.RawURLEncoding.EncodeToString(raw[:31])},
		{name: "33 bytes", token: base64.RawURLEncoding.EncodeToString(append(append([]byte{}, raw...), 0))},
	}
	for _, tt := range malformed {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			if _, err := tokenDigest(tt.token); !errors.Is(err, ErrNoSession) {
				t.Fatalf("tokenDigest error = %v, want ErrNoSession", err)
			}
		})
	}
}

// A malformed token is refused before any query, so a store with no pool is
// enough to prove the database is not reached.
func TestMalformedTokenNeverReachesDatabase(t *testing.T) {
	t.Parallel()
	s := NewPostgresStore(nil, refTime)
	if _, err := s.Resolve(t.Context(), "bad token"); !errors.Is(err, ErrNoSession) {
		t.Fatalf("Resolve error = %v, want ErrNoSession", err)
	}
	if err := s.Delete(t.Context(), "bad token"); err != nil {
		t.Fatalf("Delete of a malformed token = %v, want nil", err)
	}
}
