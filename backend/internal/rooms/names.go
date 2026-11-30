// Package rooms holds the rules of the rooms feature that need no database:
// the room name rules and the invitation token rules.
package rooms

import (
	"errors"
	"strings"
	"unicode"
	"unicode/utf8"

	"golang.org/x/text/unicode/norm"
)

// MaxNameLength is the longest room name, counted in characters (REQ-R020).
const MaxNameLength = 50

// Name rule errors. The UI shows one message for each of them (spec 7.3).
// When a name breaks more than one rule, the first one in this list that
// applies is returned: empty, then too long, then characters.
var (
	ErrNameEmpty      = errors.New("rooms: name is empty")
	ErrNameTooLong    = errors.New("rooms: name is longer than 50 characters")
	ErrNameCharacters = errors.New("rooms: name has a character that is not allowed")
)

// ValidateName normalises a room name and checks it against REQ-R020 to
// REQ-R023 and REQ-R075. It returns the name to store: NFC, with leading and
// trailing ASCII spaces removed, repeated inner ASCII spaces collapsed to one,
// and the apostrophe U+2019 replaced by U+0027. Any other white space (tab,
// no-break space and so on) is refused, never trimmed or collapsed.
func ValidateName(name string) (string, error) {
	if !utf8.ValidString(name) {
		return "", ErrNameCharacters
	}
	name = normaliseName(name)
	switch n := utf8.RuneCountInString(name); {
	case n == 0:
		return "", ErrNameEmpty
	case n > MaxNameLength:
		return "", ErrNameTooLong
	}
	for _, r := range name {
		if !isNameRune(r) {
			return "", ErrNameCharacters
		}
	}
	return name, nil
}

// normaliseName puts the name in NFC, stores the typographic apostrophe as
// U+0027, and then collapses the ASCII spaces. Other white space is left as it
// is, so that isNameRune refuses it. The input must be valid UTF-8.
func normaliseName(s string) string {
	s = norm.NFC.String(s)
	s = strings.ReplaceAll(s, "’", "'")
	return collapseSpaces(s)
}

// collapseSpaces removes the ASCII spaces (U+0020) at both ends of s and
// reduces every run of them to one. It splits on U+0020 only, so no other
// white space is trimmed, collapsed or replaced (REQ-R021).
func collapseSpaces(s string) string {
	var words []string
	for _, w := range strings.Split(s, " ") {
		if w != "" {
			words = append(words, w)
		}
	}
	return strings.Join(words, " ")
}

// isNameRune reports whether r may appear in a room name (REQ-R023): letters
// and digits of any script, the ASCII space, and the punctuation of the spec.
// Every other white space character is refused.
func isNameRune(r rune) bool {
	switch {
	case r == ' ', r == '\'':
		return true
	case unicode.Is(unicode.White_Space, r):
		return false
	case isApostropheLike(r):
		return false
	case unicode.IsLetter(r), unicode.IsDigit(r):
		return true
	}
	return strings.ContainsRune(".,!?-()&:", r)
}

// isApostropheLike reports whether r is a modifier letter that looks like an
// apostrophe. Unicode counts these as letters, so the letter rule alone would
// accept them. REQ-R023 accepts only U+0027 and U+2019 as apostrophes, the
// same rule the auth names use (account.ValidateName).
func isApostropheLike(r rune) bool {
	switch r {
	case 0x02B9, 0x02BB, 0x02BC, 0x02BD, 0x02BE, 0x02BF, 0x02C8, 0x02EE:
		return true
	}
	return false
}
