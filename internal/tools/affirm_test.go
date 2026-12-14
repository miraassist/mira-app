package tools

import (
	"testing"

	"github.com/miraassist/mira-app/internal/i18n"
)

func TestAffirmative(t *testing.T) {
	yes := []string{"Ja", "ja bitte", "Ja, mach das.", "ok", "Okay!", "jo", "mach", "Bestätigt", "Klar, schließ ab"}
	no := []string{"", "Nein", "nein danke", "ja nicht", "Ist die Tür zu?", "ja?", "Mach lieber nicht",
		"Wie spät ist es", "Lass das", "jein", "ja aber erst wenn ich weg bin und die Katze drin ist ok",
		"stopp"}
	for _, s := range yes {
		if !Affirmative(i18n.DE, s) {
			t.Errorf("Affirmative(%q) = false", s)
		}
	}
	for _, s := range no {
		if Affirmative(i18n.DE, s) {
			t.Errorf("Affirmative(%q) = true", s)
		}
	}
}

// LG-31 The yes is read in the turn's language.
func TestLG31_TheYesIsReadInTheTurnsLanguage(t *testing.T) {
	for _, c := range []struct {
		l    i18n.Lang
		text string
		want bool
	}{
		{i18n.EN, "yes", true}, {i18n.EN, "Yes, do it.", true}, {i18n.EN, "go ahead", true},
		{i18n.EN, "ja", false}, {i18n.EN, "no", false}, {i18n.EN, "yes?", false},
		{i18n.DE, "ja", true}, {i18n.DE, "yes", false}, {"fr", "oui", false},
	} {
		if got := Affirmative(c.l, c.text); got != c.want {
			t.Errorf("%s %q: %v", c.l, c.text, got)
		}
	}
}

// LG-32 Every language Mira speaks has a yes list.
func TestLG32_EveryLanguageMiraSpeaksHasAYesList(t *testing.T) {
	for _, l := range i18n.All {
		if w, ok := yesWords[l]; !ok || len(w.phrases) == 0 || len(w.negations) == 0 {
			t.Errorf("%s has no words for a plain yes", l)
		}
	}
}
