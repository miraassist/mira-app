package prompt

import (
	"strings"
	"testing"

	"github.com/miraassist/mira-app/internal/i18n"
)

// CR-04 (layer 1) The first sentence is the identity identityAs replaces, in
// every language: else a character would read "You are Mira" first.
func TestCR04_ACharacterIsNamedInTheFirstSentence(t *testing.T) {
	for _, l := range []i18n.Lang{i18n.DE, i18n.EN} {
		got := AgentLayerAs(l, "Billy", "Blubb.")
		if strings.Contains(got, textsFor(l).identity) || !strings.Contains(got, "Billy") || !strings.HasSuffix(got, "\n\nBlubb.") {
			t.Errorf("%s:\n%.300s", l, got)
		}
		if AgentLayerAs(l, "", "x") != AgentLayer(l, "x") {
			t.Errorf("%s: Mira's layer changed", l)
		}
	}
}
