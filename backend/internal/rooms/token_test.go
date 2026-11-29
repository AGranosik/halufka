package rooms_test

import (
	"bytes"
	"crypto/rand"
	"crypto/sha256"
	"errors"
	"strings"
	"testing"
	"testing/iotest"
	"time"

	"github.com/AGranosik/halufka/backend/internal/rooms"
)

// token32FF is the encoding of 32 bytes of 0xFF. Its 43rd character is '8',
// which has zero unused bits, so it is well-formed.
var token32FF = strings.Repeat("_", 42) + "8"

func TestNewToken(t *testing.T) {
	t.Parallel()

	t.Run("encodes 32 bytes as 43 base64url characters without padding", func(t *testing.T) {
		t.Parallel()
		got, err := rooms.NewToken(bytes.NewReader(bytes.Repeat([]byte{0xFF}, 32)))
		if err != nil {
			t.Fatalf("NewToken: unexpected error: %v", err)
		}
		if got != token32FF {
			t.Fatalf("NewToken = %q, want %q", got, token32FF)
		}
	})

	t.Run("output of crypto/rand is well-formed", func(t *testing.T) {
		t.Parallel()
		got, err := rooms.NewToken(rand.Reader)
		if err != nil {
			t.Fatalf("NewToken: unexpected error: %v", err)
		}
		if len(got) != 43 || !rooms.IsWellFormed(got) {
			t.Fatalf("NewToken = %q, want a well-formed token of 43 characters", got)
		}
	})

	t.Run("two tokens differ", func(t *testing.T) {
		t.Parallel()
		a, err := rooms.NewToken(rand.Reader)
		if err != nil {
			t.Fatalf("NewToken: unexpected error: %v", err)
		}
		b, err := rooms.NewToken(rand.Reader)
		if err != nil {
			t.Fatalf("NewToken: unexpected error: %v", err)
		}
		if a == b {
			t.Fatalf("two tokens are equal: %q", a)
		}
	})

	t.Run("short random source is an error", func(t *testing.T) {
		t.Parallel()
		_, err := rooms.NewToken(bytes.NewReader(make([]byte, 31)))
		if err == nil {
			t.Fatal("NewToken with 31 bytes: want an error")
		}
	})

	t.Run("failing random source is an error that wraps the cause", func(t *testing.T) {
		t.Parallel()
		_, err := rooms.NewToken(iotest.ErrReader(errTestRandom))
		if !errors.Is(err, errTestRandom) {
			t.Fatalf("NewToken error = %v, want it to wrap %v", err, errTestRandom)
		}
	})
}

var errTestRandom = errors.New("random source failed")

func TestIsWellFormed(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name string
		in   string
		want bool
	}{
		{name: "token of 0xFF bytes", in: token32FF, want: true},
		{name: "token of zero bytes", in: strings.Repeat("A", 43), want: true},
		{name: "last character Q has zero unused bits", in: strings.Repeat("A", 42) + "Q", want: true},
		{name: "last character 8 has zero unused bits", in: strings.Repeat("-", 42) + "8", want: true},
		{name: "last character 0 has zero unused bits", in: strings.Repeat("A", 42) + "0", want: true},
		{name: "last character B has non-zero unused bits", in: strings.Repeat("A", 42) + "B", want: false},
		{name: "last character C has non-zero unused bits", in: strings.Repeat("A", 42) + "C", want: false},
		{name: "last character D has non-zero unused bits", in: strings.Repeat("A", 42) + "D", want: false},
		{name: "42 characters", in: strings.Repeat("A", 42), want: false},
		{name: "44 characters", in: strings.Repeat("A", 44), want: false},
		{name: "empty", in: "", want: false},
		{name: "one character", in: "A", want: false},
		{name: "padding character", in: strings.Repeat("A", 42) + "=", want: false},
		{name: "standard base64 plus", in: strings.Repeat("A", 42) + "+", want: false},
		{name: "standard base64 slash", in: strings.Repeat("A", 42) + "/", want: false},
		{name: "newline inside", in: strings.Repeat("A", 42) + "\n", want: false},
		{name: "space", in: strings.Repeat("A", 42) + " ", want: false},
		{name: "dot", in: strings.Repeat("A", 42) + ".", want: false},
		{name: "non-ASCII letter", in: strings.Repeat("A", 41) + "é", want: false},
		{name: "fragment marker", in: "#" + strings.Repeat("A", 42), want: false},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			if got := rooms.IsWellFormed(tt.in); got != tt.want {
				t.Fatalf("IsWellFormed(%q) = %v, want %v", tt.in, got, tt.want)
			}
		})
	}
}

func TestTokenHash(t *testing.T) {
	t.Parallel()

	t.Run("is the SHA-256 of the 32 token bytes", func(t *testing.T) {
		t.Parallel()
		want := sha256.Sum256(bytes.Repeat([]byte{0xFF}, 32))
		got, err := rooms.TokenHash(token32FF)
		if err != nil {
			t.Fatalf("TokenHash: unexpected error: %v", err)
		}
		if got != want {
			t.Fatalf("TokenHash = %x, want %x", got, want)
		}
	})

	t.Run("is not the SHA-256 of the token text", func(t *testing.T) {
		t.Parallel()
		got, err := rooms.TokenHash(token32FF)
		if err != nil {
			t.Fatalf("TokenHash: unexpected error: %v", err)
		}
		if got == sha256.Sum256([]byte(token32FF)) {
			t.Fatal("TokenHash hashes the text, want the 32 bytes")
		}
	})

	t.Run("same token gives the same hash", func(t *testing.T) {
		t.Parallel()
		a, errA := rooms.TokenHash(token32FF)
		b, errB := rooms.TokenHash(token32FF)
		if errA != nil || errB != nil {
			t.Fatalf("TokenHash: unexpected errors: %v, %v", errA, errB)
		}
		if a != b {
			t.Fatal("TokenHash is not deterministic")
		}
	})

	t.Run("malformed token is refused", func(t *testing.T) {
		t.Parallel()
		_, err := rooms.TokenHash(strings.Repeat("A", 42) + "B")
		if !errors.Is(err, rooms.ErrMalformedToken) {
			t.Fatalf("TokenHash error = %v, want ErrMalformedToken", err)
		}
	})

	t.Run("empty token is refused", func(t *testing.T) {
		t.Parallel()
		_, err := rooms.TokenHash("")
		if !errors.Is(err, rooms.ErrMalformedToken) {
			t.Fatalf("TokenHash error = %v, want ErrMalformedToken", err)
		}
	})
}

func TestExpiresAt(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name      string
		createdAt time.Time
		want      time.Time
	}{
		{
			name:      "seven days after creation",
			createdAt: time.Date(2026, 11, 29, 10, 0, 0, 0, time.UTC),
			want:      time.Date(2026, 12, 6, 10, 0, 0, 0, time.UTC),
		},
		{
			name:      "across the end of a year",
			createdAt: time.Date(2026, 12, 28, 23, 30, 0, 0, time.UTC),
			want:      time.Date(2027, 1, 4, 23, 30, 0, 0, time.UTC),
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			if got := rooms.ExpiresAt(tt.createdAt); !got.Equal(tt.want) {
				t.Fatalf("ExpiresAt(%v) = %v, want %v", tt.createdAt, got, tt.want)
			}
		})
	}
}

func TestInvitationLifetimeIsSevenDays(t *testing.T) {
	t.Parallel()

	if rooms.InvitationLifetime != 7*24*time.Hour {
		t.Fatalf("InvitationLifetime = %v, want 168h", rooms.InvitationLifetime)
	}
}
