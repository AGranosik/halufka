// Package password hashes passwords with Argon2id and verifies them.
//
// Hashes use the PHC string format:
//
//	$argon2id$v=19$m=19456,t=2,p=1$<salt>$<key>
//
// with unpadded standard base64 for the salt and key.
package password

import (
	"crypto/rand"
	"crypto/subtle"
	"encoding/base64"
	"errors"
	"fmt"
	"strings"

	"golang.org/x/crypto/argon2"
)

// Argon2id policy. Verify accepts only hashes made with exactly these
// parameters, so any other encoding is reported as ErrInvalidHash.
const (
	memoryKiB   = 19 * 1024 // 19 MiB
	iterations  = 2
	parallelism = 1
	saltLen     = 16
	keyLen      = 32

	algorithm = "argon2id"
	version   = 19
	params    = "m=19456,t=2,p=1"
)

// ErrInvalidHash is returned by Verify for an encoding that is malformed or
// was not made with the Argon2id policy above.
var ErrInvalidHash = errors.New("password: invalid encoded hash")

// Hash returns the Argon2id hash of plain in PHC format, using a new random salt.
func Hash(plain string) (string, error) {
	salt := make([]byte, saltLen)
	if _, err := rand.Read(salt); err != nil {
		return "", fmt.Errorf("reading salt: %w", err)
	}
	key := derive(plain, salt)
	return fmt.Sprintf("$%s$v=%d$%s$%s$%s",
		algorithm, version, params,
		base64.RawStdEncoding.EncodeToString(salt),
		base64.RawStdEncoding.EncodeToString(key),
	), nil
}

// Verify reports whether plain matches encoded. A wrong password returns
// false and a nil error. An encoding that is malformed or not in the policy
// returns false and an error wrapping ErrInvalidHash.
func Verify(plain, encoded string) (bool, error) {
	salt, key, err := parse(encoded)
	if err != nil {
		return false, err
	}
	return subtle.ConstantTimeCompare(derive(plain, salt), key) == 1, nil
}

func derive(plain string, salt []byte) []byte {
	return argon2.IDKey([]byte(plain), salt, iterations, memoryKiB, parallelism, keyLen)
}

// parse splits a PHC string into its salt and key after checking the header.
func parse(encoded string) (salt, key []byte, err error) {
	// A valid encoding splits into: "", algorithm, version, params, salt, key.
	parts := strings.Split(encoded, "$")
	if len(parts) != 6 || parts[0] != "" {
		return nil, nil, fmt.Errorf("%w: wrong number of segments", ErrInvalidHash)
	}
	if parts[1] != algorithm {
		return nil, nil, fmt.Errorf("%w: algorithm is not %s", ErrInvalidHash, algorithm)
	}
	if parts[2] != fmt.Sprintf("v=%d", version) {
		return nil, nil, fmt.Errorf("%w: unsupported version", ErrInvalidHash)
	}
	if parts[3] != params {
		return nil, nil, fmt.Errorf("%w: unsupported parameters", ErrInvalidHash)
	}
	if salt, err = decodeSegment("salt", parts[4], saltLen); err != nil {
		return nil, nil, err
	}
	if key, err = decodeSegment("key", parts[5], keyLen); err != nil {
		return nil, nil, err
	}
	return salt, key, nil
}

func decodeSegment(name, s string, wantLen int) ([]byte, error) {
	b, err := base64.RawStdEncoding.DecodeString(s)
	if err != nil {
		return nil, fmt.Errorf("%w: %s is not unpadded base64", ErrInvalidHash, name)
	}
	if len(b) != wantLen {
		return nil, fmt.Errorf("%w: %s has %d bytes, want %d", ErrInvalidHash, name, len(b), wantLen)
	}
	return b, nil
}
