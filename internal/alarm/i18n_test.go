package alarm

import "testing"

// LG-30 (the alarm's part): light is the identifier yes; a word is no yes
// (the skill's enum refuses it before, with the values it takes).
func TestLG30_TheAlarmsLightIsTheIdentifierYes(t *testing.T) {
	for s, want := range map[string]bool{"yes": true, " yes ": true, "-": false, "": false, "ja": false, "on": false} {
		if got := wants(s); got != want {
			t.Errorf("%q: %v", s, got)
		}
	}
}
