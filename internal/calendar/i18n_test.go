package calendar

import "testing"

// LG-30 (the calendar's part): all is the identifier yes; a word is no yes.
func TestLG30_TheCalendarsAllIsTheIdentifierYes(t *testing.T) {
	for s, want := range map[string]bool{"yes": true, "": false, "ja": false, "alle": false, "all": false} {
		if got := yes(s); got != want {
			t.Errorf("%q: %v", s, got)
		}
	}
}

// The placeholder for "no calendar named" is the identifier "default",
// no word of a language (i18n decision 18): "Standard" is a calendar's name.
func TestIsDefaultTakesTheIdentifierOnly(t *testing.T) {
	for in, want := range map[string]bool{"": true, "default": true, " Default ": true, "standard": false, "Familie": false} {
		if got := IsDefault(in); got != want {
			t.Errorf("IsDefault(%q) = %v, want %v", in, got, want)
		}
	}
}
