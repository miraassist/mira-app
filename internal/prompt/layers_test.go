package prompt

import (
	"strings"
	"testing"

	"github.com/miraassist/mira-app/internal/i18n"
)

// CR-22 The code names no one: layer 1 holds what the assistant needs to act,
// who it is stands in the persona (docs/spec/characters.md, decision 13).
func TestCR22_TheCodeNamesNoOne(t *testing.T) {
	rules := map[i18n.Lang]string{i18n.DE: "Arbeitsweise:", i18n.EN: "How you work:"}
	for _, l := range []i18n.Lang{i18n.DE, i18n.EN} {
		got := AgentLayer(l, "")
		if strings.Contains(got, "Mira") || strings.Contains(got, "Du bist") || strings.Contains(got, "You are") || !strings.Contains(got, rules[l]) {
			t.Errorf("%s:\n%.400s", l, got)
		}
		if !strings.HasSuffix(AgentLayer(l, "Du bist Billy."), "\n\nDu bist Billy.") {
			t.Errorf("%s: the persona is not appended", l)
		}
	}
	if StartPersona(i18n.DE) != "Du bist Mira, die Sprachassistentin dieses Haushalts." || !strings.HasPrefix(StartPersona(i18n.EN), "You are Mira") {
		t.Errorf("starting texts %q %q", StartPersona(i18n.DE), StartPersona(i18n.EN))
	}
}
