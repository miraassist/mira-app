package choices

import (
	"testing"

	"github.com/miraassist/mira-app/internal/i18n"
)

// The buttons of a private question exist in every language Mira speaks
// (docs/spec/i18n.md, step 10).
func TestLabelsInEveryLanguage(t *testing.T) {
	// Other is a target's own button only (decision 16): empty in Mira's
	// labels, in every language alike.
	de, it := ownLabels[i18n.DE], ownLabels[i18n.IT]
	for name, pair := range map[string][2]string{"Yes": {de.Yes, it.Yes}, "No": {de.No, it.No}, "Reply": {de.Reply, it.Reply},
		"Proposal": {de.Proposal, it.Proposal}, "Other": {de.Other, it.Other}, "Dismiss": {de.Dismiss, it.Dismiss}, "Ask": {de.Ask, it.Ask}} {
		if (pair[0] == "") != (pair[1] == "") {
			t.Errorf("%s: German %q, Italian %q", name, pair[0], pair[1])
		}
	}
	if m := i18n.Missing(answerTexts); len(m) > 0 {
		t.Errorf("answers missing: %v", m)
	}
	if LabelsFor(i18n.IT).Yes != "Sì" {
		t.Errorf("Italian: %+v", LabelsFor(i18n.IT))
	}
}
