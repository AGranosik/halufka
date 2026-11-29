package rooms_test

import (
	"errors"
	"strings"
	"testing"

	"github.com/AGranosik/halufka/backend/internal/rooms"
)

func TestValidateName(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name    string
		in      string
		want    string
		wantErr error
	}{
		// Trimming and collapsing spaces (REQ-R021).
		{name: "plain name", in: "Trip", want: "Trip"},
		{name: "leading and trailing spaces are removed", in: "  Trip  ", want: "Trip"},
		{name: "repeated inner spaces collapse to one", in: "Trip   to  Rome", want: "Trip to Rome"},
		{name: "single inner space is kept", in: "Trip to Rome", want: "Trip to Rome"},
		{name: "tab and newline count as spaces", in: "Trip\t\nRome", want: "Trip Rome"},

		// Empty names (REQ-R022).
		{name: "empty", in: "", wantErr: rooms.ErrNameEmpty},
		{name: "only spaces", in: "   ", wantErr: rooms.ErrNameEmpty},
		{name: "only white space", in: " \t\n ", wantErr: rooms.ErrNameEmpty},

		// Length in characters, after normalisation (REQ-R020, REQ-R075).
		{name: "one character", in: "a", want: "a"},
		{name: "fifty ASCII characters", in: strings.Repeat("a", 50), want: strings.Repeat("a", 50)},
		{name: "fifty-one ASCII characters", in: strings.Repeat("a", 51), wantErr: rooms.ErrNameTooLong},
		{name: "fifty two-byte characters are fifty characters", in: strings.Repeat("é", 50), want: strings.Repeat("é", 50)},
		{name: "fifty-one two-byte characters", in: strings.Repeat("é", 51), wantErr: rooms.ErrNameTooLong},
		{name: "fifty three-byte characters are fifty characters", in: strings.Repeat("東", 50), want: strings.Repeat("東", 50)},
		{name: "length counts characters, not bytes", in: strings.Repeat("東", 48) + "ab", want: strings.Repeat("東", 48) + "ab"},
		{name: "one character over with multi-byte characters", in: strings.Repeat("東", 49) + "ab", wantErr: rooms.ErrNameTooLong},
		{name: "fifty decomposed accents are fifty characters after NFC", in: strings.Repeat("é", 50), want: strings.Repeat("é", 50)},
		{name: "spaces around fifty characters are not counted", in: "  " + strings.Repeat("a", 50) + "  ", want: strings.Repeat("a", 50)},
		{name: "repeated spaces inside do not count after collapsing", in: "a" + strings.Repeat(" ", 10) + "b", want: "a b"},

		// Unicode normalisation to NFC (REQ-R075; AC-R034).
		{name: "decomposed e acute is stored as one character", in: "Café", want: "Café"},
		{name: "precomposed e acute is kept", in: "Café", want: "Café"},

		// Apostrophes: U+2019 is stored as U+0027 (REQ-R023, REQ-R075; AC-R034).
		{name: "typographic apostrophe is stored as straight", in: "Ola’s", want: "Ola's"},
		{name: "straight apostrophe is kept", in: "Ola's", want: "Ola's"},
		{name: "apostrophe at the start", in: "'Tis", want: "'Tis"},
		{name: "U+2018 left single quotation mark is refused", in: "Ola‘s", wantErr: rooms.ErrNameCharacters},
		{name: "U+02BC modifier letter apostrophe is refused", in: "Olaʼs", wantErr: rooms.ErrNameCharacters},
		{name: "backtick is refused", in: "Ola`s", wantErr: rooms.ErrNameCharacters},

		// Letters and digits of any script (REQ-R023).
		{name: "accented letters", in: "Zażółć", want: "Zażółć"},
		{name: "Greek", in: "Ελλάδα", want: "Ελλάδα"},
		{name: "Japanese", in: "東京", want: "東京"},
		{name: "ASCII digits", in: "Room 2026", want: "Room 2026"},
		{name: "Arabic-Indic digit", in: "٣ rooms", want: "٣ rooms"},

		// Allowed punctuation (REQ-R023).
		{name: "allowed punctuation", in: "Hi, there! Who? Me - (you) & them: ok.", want: "Hi, there! Who? Me - (you) & them: ok."},

		// Characters outside the allowed set (REQ-R023).
		{name: "underscore", in: "a_b", wantErr: rooms.ErrNameCharacters},
		{name: "slash", in: "a/b", wantErr: rooms.ErrNameCharacters},
		{name: "double quote", in: "a\"b", wantErr: rooms.ErrNameCharacters},
		{name: "at sign", in: "a@b", wantErr: rooms.ErrNameCharacters},
		{name: "hash", in: "#1", wantErr: rooms.ErrNameCharacters},
		{name: "plus", in: "a+b", wantErr: rooms.ErrNameCharacters},
		{name: "semicolon", in: "a;b", wantErr: rooms.ErrNameCharacters},
		{name: "angle brackets", in: "<b>x</b>", wantErr: rooms.ErrNameCharacters},
		{name: "emoji", in: "Trip 🙂", wantErr: rooms.ErrNameCharacters},
		{name: "control character", in: "a\x00b", wantErr: rooms.ErrNameCharacters},
		{name: "lone combining mark", in: "́", wantErr: rooms.ErrNameCharacters},
		{name: "invalid UTF-8", in: "a\xffb", wantErr: rooms.ErrNameCharacters},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			got, err := rooms.ValidateName(tt.in)
			if tt.wantErr != nil {
				if !errors.Is(err, tt.wantErr) {
					t.Fatalf("ValidateName(%q) error = %v, want %v", tt.in, err, tt.wantErr)
				}
				return
			}
			if err != nil {
				t.Fatalf("ValidateName(%q) unexpected error: %v", tt.in, err)
			}
			if got != tt.want {
				t.Fatalf("ValidateName(%q) = %q, want %q", tt.in, got, tt.want)
			}
		})
	}
}

func TestValidateNameErrorsAreDistinct(t *testing.T) {
	t.Parallel()

	errs := []error{rooms.ErrNameEmpty, rooms.ErrNameTooLong, rooms.ErrNameCharacters}
	for i, a := range errs {
		for j, b := range errs {
			if i != j && errors.Is(a, b) {
				t.Fatalf("errors %d and %d match each other", i, j)
			}
		}
	}
}
