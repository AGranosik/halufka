package password_test

import (
	"encoding/base64"
	"errors"
	"strings"
	"testing"

	"golang.org/x/crypto/argon2"

	"github.com/AGranosik/halufka/backend/internal/password"
)

const (
	testHeader  = "$argon2id$v=19$m=19456,t=2,p=1$"
	testSaltLen = 16
	testKeyLen  = 32
)

func mustHash(t *testing.T, plain string) string {
	t.Helper()
	encoded, err := password.Hash(plain)
	if err != nil {
		t.Fatalf("Hash(%q): %v", plain, err)
	}
	return encoded
}

func decodeSegment(t *testing.T, segment string) []byte {
	t.Helper()
	b, err := base64.RawStdEncoding.DecodeString(segment)
	if err != nil {
		t.Fatalf("segment %q is not raw base64: %v", segment, err)
	}
	return b
}

func TestHashEncodesPHCStringWithArgon2idParameters(t *testing.T) {
	t.Parallel()

	encoded := mustHash(t, "correct horse battery")

	if !strings.HasPrefix(encoded, testHeader) {
		t.Fatalf("Hash() = %q, want prefix %q", encoded, testHeader)
	}
	parts := strings.Split(encoded, "$")
	if len(parts) != 6 {
		t.Fatalf("Hash() has %d '$' segments, want 6: %q", len(parts), encoded)
	}
	if got := len(decodeSegment(t, parts[4])); got != testSaltLen {
		t.Errorf("salt length = %d, want %d", got, testSaltLen)
	}
	if got := len(decodeSegment(t, parts[5])); got != testKeyLen {
		t.Errorf("key length = %d, want %d", got, testKeyLen)
	}
}

func TestHashKeyMatchesArgon2idWithPolicyParameters(t *testing.T) {
	t.Parallel()

	const plain = "correct horse battery"
	parts := strings.Split(mustHash(t, plain), "$")
	salt := decodeSegment(t, parts[4])
	gotKey := decodeSegment(t, parts[5])

	// 19 MiB is 19456 KiB; 2 iterations; parallelism 1; 32-byte key.
	wantKey := argon2.IDKey([]byte(plain), salt, 2, 19*1024, 1, testKeyLen)
	if string(gotKey) != string(wantKey) {
		t.Fatal("stored key is not Argon2id(plain, salt) with 19 MiB, 2 iterations, parallelism 1")
	}
}

func TestHashIsSaltedPerCall(t *testing.T) {
	t.Parallel()

	const plain = "same password"
	first := mustHash(t, plain)
	second := mustHash(t, plain)
	if first == second {
		t.Fatal("two Hash calls with the same password returned the same encoding")
	}
}

func TestVerify(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name       string
		hashedFrom string
		checked    string
		want       bool
	}{
		{name: "correct password", hashedFrom: "correct horse", checked: "correct horse", want: true},
		{name: "wrong password", hashedFrom: "correct horse", checked: "wrong horse", want: false},
		{name: "case differs", hashedFrom: "correct horse", checked: "Correct horse", want: false},
		{name: "prefix only", hashedFrom: "correct horse", checked: "correct", want: false},
		{name: "empty password", hashedFrom: "", checked: "", want: true},
		{name: "empty against non-empty", hashedFrom: "correct horse", checked: "", want: false},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			encoded := mustHash(t, tt.hashedFrom)

			got, err := password.Verify(tt.checked, encoded)
			if err != nil {
				t.Fatalf("Verify: unexpected error: %v", err)
			}
			if got != tt.want {
				t.Errorf("Verify() = %t, want %t", got, tt.want)
			}
		})
	}
}

func TestVerifyRejectsMalformedAndForeignEncodings(t *testing.T) {
	t.Parallel()

	valid := mustHash(t, "correct horse")
	validParts := strings.Split(valid, "$")
	salt := validParts[4]
	key := validParts[5]
	shortSalt := base64.RawStdEncoding.EncodeToString(make([]byte, 8))
	shortKey := base64.RawStdEncoding.EncodeToString(make([]byte, 16))

	tests := []struct {
		name    string
		encoded string
	}{
		{name: "empty", encoded: ""},
		{name: "plain text", encoded: "correct horse"},
		{name: "missing key segment", encoded: "$argon2id$v=19$m=19456,t=2,p=1$" + salt},
		{name: "extra segment", encoded: valid + "$extra"},
		{name: "argon2i instead of argon2id", encoded: strings.Replace(valid, "argon2id", "argon2i", 1)},
		{name: "argon2d instead of argon2id", encoded: strings.Replace(valid, "argon2id", "argon2d", 1)},
		{name: "bcrypt", encoded: "$2a$10$N9qo8uLOickgx2ZMRZoMyeIjZAgcfl7p92ldGxad68LJZdL17lhWy"},
		{name: "other version", encoded: strings.Replace(valid, "v=19", "v=16", 1)},
		{name: "other memory", encoded: strings.Replace(valid, "m=19456", "m=4096", 1)},
		{name: "other iterations", encoded: strings.Replace(valid, "t=2", "t=3", 1)},
		{name: "other parallelism", encoded: strings.Replace(valid, "p=1", "p=4", 1)},
		{name: "salt is not base64", encoded: "$argon2id$v=19$m=19456,t=2,p=1$!!!$" + key},
		{name: "key is not base64", encoded: "$argon2id$v=19$m=19456,t=2,p=1$" + salt + "$!!!"},
		{name: "padded key", encoded: "$argon2id$v=19$m=19456,t=2,p=1$" + salt + "$" + key + "="},
		{name: "empty salt", encoded: "$argon2id$v=19$m=19456,t=2,p=1$$" + key},
		{name: "short salt", encoded: "$argon2id$v=19$m=19456,t=2,p=1$" + shortSalt + "$" + key},
		{name: "short key", encoded: "$argon2id$v=19$m=19456,t=2,p=1$" + salt + "$" + shortKey},
		{name: "empty key", encoded: "$argon2id$v=19$m=19456,t=2,p=1$" + salt + "$"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			got, err := password.Verify("correct horse", tt.encoded)
			if !errors.Is(err, password.ErrInvalidHash) {
				t.Fatalf("Verify() error = %v, want ErrInvalidHash", err)
			}
			if got {
				t.Error("Verify() = true for a malformed encoding, want false")
			}
		})
	}
}

// FuzzVerify checks that no input makes Verify panic. Under plain go test
// only the seed corpus runs.
func FuzzVerify(f *testing.F) {
	f.Add("")
	f.Add("$")
	f.Add("$argon2id$")
	f.Add("$argon2id$v=19$m=19456,t=2,p=1$$")
	f.Add("$argon2id$v=19$m=19456,t=2,p=1$AAAAAAAAAAAAAAAAAAAAAA$AAAA")
	f.Add("$2a$10$N9qo8uLOickgx2ZMRZoMyeIjZAgcfl7p92ldGxad68LJZdL17lhWy")

	f.Fuzz(func(t *testing.T, encoded string) {
		_, _ = password.Verify("correct horse", encoded)
	})
}
