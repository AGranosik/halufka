package rooms

import (
	"crypto/sha256"
	"encoding/base64"
	"errors"
	"fmt"
	"io"
	"time"
)

// TokenBytes is the size of an invitation token before encoding (REQ-R049).
const TokenBytes = 32

// tokenLength is the length of an encoded token: 32 bytes in base64url
// without padding is 43 characters (REQ-R076).
const tokenLength = 43

// InvitationLifetime is how long an invitation link is valid after it is
// created (REQ-R011).
const InvitationLifetime = 7 * 24 * time.Hour

// ErrMalformedToken reports a token that is not well-formed (REQ-R076).
var ErrMalformedToken = errors.New("rooms: malformed invitation token")

// NewToken returns a new invitation token: TokenBytes read from random, encoded
// as base64url without padding (REQ-R049). Production code passes
// crypto/rand.Reader.
func NewToken(random io.Reader) (string, error) {
	var raw [TokenBytes]byte
	if _, err := io.ReadFull(random, raw[:]); err != nil {
		return "", fmt.Errorf("rooms: reading token bytes: %w", err)
	}
	return base64.RawURLEncoding.EncodeToString(raw[:]), nil
}

// IsWellFormed reports whether text is a well-formed token (REQ-R076): 43
// characters of the base64url alphabet, no padding, and zero unused bits in
// the 43rd character.
func IsWellFormed(text string) bool {
	_, err := decodeToken(text)
	return err == nil
}

// TokenHash returns the SHA-256 hash of the token's bytes (REQ-R049). The
// server stores this hash and never the token. It returns ErrMalformedToken
// when text is not well-formed.
func TokenHash(token string) ([sha256.Size]byte, error) {
	raw, err := decodeToken(token)
	if err != nil {
		return [sha256.Size]byte{}, err
	}
	return sha256.Sum256(raw), nil
}

// ExpiresAt returns the expiry of an invitation link created at createdAt
// (REQ-R011). The caller passes the time from the application clock.
func ExpiresAt(createdAt time.Time) time.Time {
	return createdAt.Add(InvitationLifetime)
}

// decodeToken returns the TokenBytes behind a well-formed token. The alphabet
// is checked by hand, because the base64 decoder skips line breaks.
func decodeToken(text string) ([]byte, error) {
	if len(text) != tokenLength || !inBase64URLAlphabet(text) {
		return nil, ErrMalformedToken
	}
	// Strict decoding rejects non-zero unused bits in the last character.
	raw, err := base64.RawURLEncoding.Strict().DecodeString(text)
	if err != nil {
		return nil, ErrMalformedToken
	}
	return raw, nil
}

func inBase64URLAlphabet(s string) bool {
	for i := range len(s) {
		c := s[i]
		switch {
		case 'A' <= c && c <= 'Z', 'a' <= c && c <= 'z', '0' <= c && c <= '9':
		case c == '-', c == '_':
		default:
			return false
		}
	}
	return true
}
