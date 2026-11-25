package account_test

import (
	"errors"
	"strings"
	"testing"

	"github.com/AGranosik/halufka/backend/internal/account"
)

// checkValidation fails the test unless err is nil when wantCode is empty,
// or a ValidationError for field with wantCode otherwise.
func checkValidation(t *testing.T, err error, field account.Field, wantCode account.Code) {
	t.Helper()
	if wantCode == "" {
		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}
		return
	}
	var ve account.ValidationError
	if !errors.As(err, &ve) {
		t.Fatalf("error = %v, want ValidationError{%s, %s}", err, field, wantCode)
	}
	if ve.Field != field || ve.Code != wantCode {
		t.Fatalf("error = {%s, %s}, want {%s, %s}", ve.Field, ve.Code, field, wantCode)
	}
}

func TestValidateLogin(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name     string
		in       string
		wantCode account.Code
	}{
		{name: "five characters", in: "abcde"},
		{name: "upper and lower case", in: "AbCdE"},
		{name: "digits dot underscore hyphen", in: "a.b_c-1"},
		{name: "thirty characters", in: "abcdefghijklmnopqrstuvwxyz1234"},
		{name: "four characters", in: "abcd", wantCode: account.CodeLength},
		{name: "thirty-one characters", in: "abcdefghijklmnopqrstuvwxyz12345", wantCode: account.CodeLength},
		{name: "empty", in: "", wantCode: account.CodeLength},
		{name: "accented letter", in: "josé123", wantCode: account.CodeCharacters},
		{name: "space inside", in: "abc de", wantCode: account.CodeWhitespace},
		{name: "leading space is not trimmed", in: " abcde", wantCode: account.CodeWhitespace},
		{name: "trailing space is not trimmed", in: "abcde ", wantCode: account.CodeWhitespace},
		{name: "tab", in: "abc\tde", wantCode: account.CodeWhitespace},
		{name: "no-break space", in: "ab cde", wantCode: account.CodeWhitespace},
		{name: "exclamation mark", in: "abcd!e", wantCode: account.CodeCharacters},
		{name: "at sign", in: "abc@de", wantCode: account.CodeCharacters},
		{name: "invalid utf-8", in: "abc\xffde", wantCode: account.CodeCharacters},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			checkValidation(t, account.ValidateLogin(tt.in), account.FieldLogin, tt.wantCode)
		})
	}
}

func TestValidatePassword(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name     string
		in       string
		wantCode account.Code
	}{
		{name: "eight characters", in: "12345678"},
		{name: "seven characters", in: "1234567", wantCode: account.CodeLength},
		{name: "empty", in: "", wantCode: account.CodeLength},
		{name: "one hundred and twenty-eight characters", in: strings.Repeat("a", 128)},
		{name: "one hundred and twenty-nine characters", in: strings.Repeat("a", 129), wantCode: account.CodeLength},
		{name: "one hundred and twenty-eight code points of two bytes", in: strings.Repeat("é", 128)},
		{name: "one hundred and twenty-nine code points of two bytes", in: strings.Repeat("é", 129), wantCode: account.CodeLength},
		{name: "length counts code points not bytes", in: "ééééééé", wantCode: account.CodeLength},
		{name: "eight code points of two bytes", in: "éééééééé"},
		{name: "unicode letters", in: "passwörd"},
		{name: "space inside", in: "pass word", wantCode: account.CodeWhitespace},
		{name: "trailing space is not trimmed", in: "password ", wantCode: account.CodeWhitespace},
		{name: "leading space is not trimmed", in: " password", wantCode: account.CodeWhitespace},
		{name: "tab", in: "pass\tword", wantCode: account.CodeWhitespace},
		{name: "no-break space", in: "pass word", wantCode: account.CodeWhitespace},
		{name: "ideographic space", in: "pass　word", wantCode: account.CodeWhitespace},
		{name: "invalid utf-8", in: "\xff\xfe1234567", wantCode: account.CodeCharacters},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			checkValidation(t, account.ValidatePassword(tt.in), account.FieldPassword, tt.wantCode)
		})
	}
}

type personNameValidator struct {
	name     string
	field    account.Field
	validate func(string) (string, error)
}

func personNameValidators() []personNameValidator {
	return []personNameValidator{
		{name: "name", field: account.FieldName, validate: account.ValidateName},
		{name: "surname", field: account.FieldSurname, validate: account.ValidateSurname},
	}
}

func TestValidatePersonName(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name     string
		in       string
		want     string
		wantCode account.Code
	}{
		{name: "two characters", in: "Jo", want: "Jo"},
		{name: "one character", in: "J", wantCode: account.CodeLength},
		{name: "empty", in: "", wantCode: account.CodeLength},
		{name: "only spaces", in: "   ", wantCode: account.CodeLength},
		{name: "one character after trimming", in: "  J  ", wantCode: account.CodeLength},
		{name: "leading and trailing spaces removed", in: "  Jose  ", want: "Jose"},
		{name: "accented letters", in: "José", want: "José"},
		{name: "letters outside ascii", in: "Łukasz", want: "Łukasz"},
		{name: "inner space", in: "Mary Ann Smith", want: "Mary Ann Smith"},
		{name: "hyphen", in: "Anne-Marie", want: "Anne-Marie"},
		{name: "apostrophe", in: "D'Arcy", want: "D'Arcy"},
		{name: "typographic apostrophe is stored as plain", in: "D’Arcy", want: "D'Arcy"},
		{name: "typographic apostrophe at the start", in: "’Brien", want: "'Brien"},
		{name: "typographic apostrophe with edge spaces", in: "  O’Brien  ", want: "O'Brien"},
		{name: "modifier letter apostrophe U+02BC is rejected", in: "DʼArcy", wantCode: account.CodeCharacters},
		{name: "other modifier letter apostrophes are rejected", in: "DʻArcy", wantCode: account.CodeCharacters},
		{name: "inner no-break space is rejected", in: "Mary Ann", wantCode: account.CodeWhitespace},
		{name: "decomposed accent is composed", in: "José", want: "José"},
		{name: "decomposed accent with edge spaces", in: " José\t", want: "José"},
		{name: "decomposed accents count as code points", in: strings.Repeat("é", 50), want: strings.Repeat("é", 50)},
		{name: "decomposed accents over the limit", in: strings.Repeat("é", 51), wantCode: account.CodeLength},
		{name: "sharp s is kept", in: "Straße", want: "Straße"},
		{name: "edge tab and newline removed", in: "\tJose\n", want: "Jose"},
		{name: "fifty characters", in: strings.Repeat("a", 50), want: strings.Repeat("a", 50)},
		{name: "fifty-one characters", in: strings.Repeat("a", 51), wantCode: account.CodeLength},
		{name: "fifty accented characters", in: strings.Repeat("é", 50), want: strings.Repeat("é", 50)},
		{name: "digit", in: "Jose1", wantCode: account.CodeCharacters},
		{name: "digit only", in: "12", wantCode: account.CodeCharacters},
		{name: "dot", in: "Jo.se", wantCode: account.CodeCharacters},
		{name: "at sign", in: "Jo@se", wantCode: account.CodeCharacters},
		{name: "tab inside", in: "Jo\tse", wantCode: account.CodeWhitespace},
		{name: "no-break space inside", in: "Jo se", wantCode: account.CodeWhitespace},
		{name: "invalid utf-8", in: "Jo\xffse", wantCode: account.CodeCharacters},
	}
	for _, validator := range personNameValidators() {
		for _, tt := range tests {
			t.Run(validator.name+"/"+tt.name, func(t *testing.T) {
				t.Parallel()
				got, err := validator.validate(tt.in)
				checkValidation(t, err, validator.field, tt.wantCode)
				if tt.wantCode == "" && got != tt.want {
					t.Errorf("returned value = %q, want %q", got, tt.want)
				}
			})
		}
	}
}

func TestEquivalentPersonNamesValidateToSameKey(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name string
		a, b string
	}{
		{name: "typographic and plain apostrophe", a: "D’Arcy", b: "D'Arcy"},
		{name: "decomposed and composed accent", a: "José", b: "José"},
		{name: "sharp s and ss", a: "Straße", b: "STRASSE"},
		{name: "edge spaces and case", a: "  D’ARCY\t", b: "d'arcy"},
	}
	for _, validator := range personNameValidators() {
		for _, tt := range tests {
			t.Run(validator.name+"/"+tt.name, func(t *testing.T) {
				t.Parallel()
				gotA, errA := validator.validate(tt.a)
				if errA != nil {
					t.Fatalf("validate(%q) error: %v", tt.a, errA)
				}
				gotB, errB := validator.validate(tt.b)
				if errB != nil {
					t.Fatalf("validate(%q) error: %v", tt.b, errB)
				}
				if account.ComparisonKey(gotA) != account.ComparisonKey(gotB) {
					t.Errorf("ComparisonKey(%q) != ComparisonKey(%q)", gotA, gotB)
				}
			})
		}
	}
}

func TestComparisonKeyFoldsSharpS(t *testing.T) {
	t.Parallel()

	want := account.ComparisonKey("strasse")
	for _, v := range []string{"Straße", "STRASSE", "Strasse"} {
		t.Run(v, func(t *testing.T) {
			t.Parallel()
			if got := account.ComparisonKey(v); got != want {
				t.Errorf("ComparisonKey(%q) = %q, want %q", v, got, want)
			}
		})
	}
}

func TestComparisonKeyIgnoresCaseAndAccents(t *testing.T) {
	t.Parallel()

	const base = "Jose"
	variants := []string{
		"jose",
		"JOSE",
		"José",
		"JOSÉ",
		"jOSé",
		"José", // decomposed accent
		"JOSÉ",
	}
	want := account.ComparisonKey(base)
	for _, v := range variants {
		t.Run(v, func(t *testing.T) {
			t.Parallel()
			if got := account.ComparisonKey(v); got != want {
				t.Errorf("ComparisonKey(%q) = %q, want %q", v, got, want)
			}
		})
	}
}

func TestComparisonKeyKeepsDifferentLettersApart(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name string
		a, b string
	}{
		{name: "different letter", a: "Jose", b: "Joze"},
		{name: "missing letter", a: "Jose", b: "Jos"},
		{name: "different surname", a: "Kowalski", b: "Kowalsky"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			if account.ComparisonKey(tt.a) == account.ComparisonKey(tt.b) {
				t.Errorf("ComparisonKey(%q) == ComparisonKey(%q), want different keys", tt.a, tt.b)
			}
		})
	}
}

func TestComparisonKeyFoldsNonASCIILetters(t *testing.T) {
	t.Parallel()

	want := account.ComparisonKey("Łukasz")
	for _, v := range []string{"łukasz", "ŁUKASZ"} {
		if got := account.ComparisonKey(v); got != want {
			t.Errorf("ComparisonKey(%q) = %q, want %q", v, got, want)
		}
	}
}

func TestPairKey(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name  string
		a     [2]string
		b     [2]string
		equal bool
	}{
		{name: "same pair", a: [2]string{"José", "Kowalski"}, b: [2]string{"José", "Kowalski"}, equal: true},
		{name: "case and accents ignored", a: [2]string{"José", "Kowalski"}, b: [2]string{"JOSE", "KOWALSKI"}, equal: true},
		{name: "order matters", a: [2]string{"Ann", "Lee"}, b: [2]string{"Lee", "Ann"}, equal: false},
		{name: "boundary is not ambiguous", a: [2]string{"Ann", "Lee"}, b: [2]string{"An", "nLee"}, equal: false},
		{name: "different surname", a: [2]string{"Jose", "Kowalski"}, b: [2]string{"Jose", "Nowak"}, equal: false},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			got := account.PairKey(tt.a[0], tt.a[1]) == account.PairKey(tt.b[0], tt.b[1])
			if got != tt.equal {
				t.Errorf("PairKey equality = %t, want %t", got, tt.equal)
			}
		})
	}
}
