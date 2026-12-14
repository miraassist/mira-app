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
