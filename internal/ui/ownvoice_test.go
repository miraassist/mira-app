package ui

import (
	"bytes"
	"testing"
)

// OK-18 The person's settings say that own calendars and lists come by
// voice only with voice recognition (docs/spec/personal-calendars.md,
// decision 13): the sentence in every language, under the fields of a
// person's card and under the table of persons.
func TestOK18_ThePersonsSettingsSayOwnCalendarsComeByVoiceOnlyWithVoiceRecognition(t *testing.T) {
	for _, want := range []string{
		`"own_voice": "Per Sprache nur mit Stimmerkennung; im eigenen Chat immer."`,
		`"own_voice": "By voice only with voice recognition; in your own chat always."`,
		`"own_voice": "A voce solo con il riconoscimento vocale; nella propria chat sempre."`,
		`<p class="hint">${T.own_voice}</p>` + "`;",
		`<p class="hint">${T.own_hint} ${T.own_voice}</p>`,
	} {
		if !bytes.Contains(page, []byte(want)) {
			t.Errorf("the page lacks %s", want)
		}
	}
}
