// Package account holds the account input rules and the comparison keys
// used to check logins and name pairs for uniqueness.
package account

import (
	"fmt"
	"strings"
	"unicode"
	"unicode/utf8"

	"golang.org/x/text/cases"
	"golang.org/x/text/unicode/norm"
)

// Field names the input a validation rule applies to.
type Field string

// Fields reported by ValidationError.
const (
	FieldLogin    Field = "login"
	FieldPassword Field = "password"
	FieldName     Field = "name"
	FieldSurname  Field = "surname"
)

// Code names the rule that failed.
type Code string

// Codes reported by ValidationError.
const (
	CodeLength     Code = "length"
	CodeCharacters Code = "characters"
	CodeWhitespace Code = "whitespace"
)

// ValidationError reports which field broke which rule. It carries no
// user-facing text; the UI owns the wording.
type ValidationError struct {
	Field Field
	Code  Code
}

func (e ValidationError) Error() string {
	return fmt.Sprintf("account: invalid %s (%s)", e.Field, e.Code)
}

// Lengths are counted in code points.
const (
	loginMin      = 5
	loginMax      = 30
	passwordMin   = 8
	passwordMax   = 128
	personNameMin = 2
	personNameMax = 50
)

// ValidateLogin accepts 5 to 30 ASCII letters, digits, dots, underscores and
// hyphens. The value is not trimmed.
func ValidateLogin(login string) error {
	if err := checkLength(FieldLogin, login, loginMin, loginMax); err != nil {
		return err
	}
	return checkRunes(FieldLogin, login, isLoginRune)
}

// ValidatePassword accepts 8 to 128 code points with no white space. The
// value is not trimmed.
func ValidatePassword(password string) error {
	if !utf8.ValidString(password) {
		return ValidationError{Field: FieldPassword, Code: CodeCharacters}
	}
	if err := checkLength(FieldPassword, password, passwordMin, passwordMax); err != nil {
		return err
	}
	return checkRunes(FieldPassword, password, isPasswordRune)
}

// ValidateName normalises the name, then accepts 2 to 50 code points made of
// letters, spaces, hyphens and apostrophes. Normalisation puts the text in NFC,
// trims leading and trailing spaces and replaces the typographic apostrophe
// U+2019 with U+0027. It returns the normalised name.
func ValidateName(name string) (string, error) {
	return validatePersonName(FieldName, name)
}

// ValidateSurname follows the same rules as ValidateName and returns the
// normalised surname.
func ValidateSurname(surname string) (string, error) {
	return validatePersonName(FieldSurname, surname)
}

func validatePersonName(field Field, s string) (string, error) {
	if !utf8.ValidString(s) {
		return "", ValidationError{Field: field, Code: CodeCharacters}
	}
	s = normalisePersonName(s)
	if err := checkLength(field, s, personNameMin, personNameMax); err != nil {
		return "", err
	}
	if err := checkRunes(field, s, isPersonNameRune); err != nil {
		return "", err
	}
	return s, nil
}

// normalisePersonName puts s in NFC so that an accent typed as two code points
// equals the single code point form. It then trims spaces at the edges and
// stores the typographic apostrophe U+2019 as U+0027. The input must be valid
// UTF-8.
func normalisePersonName(s string) string {
	s = norm.NFC.String(s)
	s = strings.TrimSpace(s)
	return strings.ReplaceAll(s, "’", "'")
}

func checkLength(field Field, s string, minLen, maxLen int) error {
	n := utf8.RuneCountInString(s)
	if n < minLen || n > maxLen {
		return ValidationError{Field: field, Code: CodeLength}
	}
	return nil
}

// checkRunes returns the first rule break in s. A rune that is white space
// is reported as CodeWhitespace, any other rejected rune as CodeCharacters.
func checkRunes(field Field, s string, allowed func(rune) bool) error {
	for _, r := range s {
		if allowed(r) {
			continue
		}
		if unicode.IsSpace(r) {
			return ValidationError{Field: field, Code: CodeWhitespace}
		}
		return ValidationError{Field: field, Code: CodeCharacters}
	}
	return nil
}

func isLoginRune(r rune) bool {
	switch {
	case r >= 'A' && r <= 'Z', r >= 'a' && r <= 'z', r >= '0' && r <= '9':
		return true
	case r == '.', r == '_', r == '-':
		return true
	}
	return false
}

func isPasswordRune(r rune) bool {
	return !unicode.IsSpace(r)
}

// apostropheLikeLetters are modifier letters that look like an apostrophe. Unicode
// counts them as letters, so the letter rule alone would accept them. REQ-037
// accepts only U+0027 and U+2019 as apostrophes (OQ-79 part 2).
var apostropheLikeLetters = map[rune]bool{
	0x02B9: true, // modifier letter prime
	0x02BB: true, // modifier letter turned comma
	0x02BC: true, // modifier letter apostrophe
	0x02BD: true, // modifier letter reversed comma
	0x02BE: true, // modifier letter right half ring
	0x02BF: true, // modifier letter left half ring
	0x02C8: true, // modifier letter vertical line
	0x02EE: true, // modifier letter double apostrophe
}

func isPersonNameRune(r rune) bool {
	if apostropheLikeLetters[r] {
		return false
	}
	return unicode.IsLetter(r) || r == ' ' || r == '-' || r == '\''
}

// ComparisonKey returns a key that ignores case and accents. It is used for
// logins, which are ASCII. It does not agree with the database for every letter
// of a name (the database also treats l with stroke as l), so stored names are
// compared by the database collation halufka_ci_ai (REQ-010). Two strings that differ only in letter case or accents give the
// same key: the text is decomposed (NFD), combining marks are removed, the
// result is case folded, and it is recomposed (NFC). Keys are not for
// display. Compare keys of validated input.
func ComparisonKey(s string) string {
	decomposed := norm.NFD.String(s)
	unmarked := strings.Map(func(r rune) rune {
		if unicode.Is(unicode.Mn, r) {
			return -1
		}
		return r
	}, decomposed)
	// A Caser keeps state, so it is created for each call and not shared.
	folded := cases.Fold().String(unmarked)
	return norm.NFC.String(folded)
}

// PairKey returns the ComparisonKey form of a name and surname pair. It is not
// the uniqueness rule (see ComparisonKey). Pass validated names. Validated names cannot contain NUL, so
// the separator keeps the two parts apart.
func PairKey(name, surname string) string {
	return ComparisonKey(name) + "\x00" + ComparisonKey(surname)
}
