package waiting

import (
	"testing"

	"github.com/miraassist/mira-app/internal/i18n"
)

// The waiting video is German or English; Italian gets the English one
// (docs/spec/i18n.md, step 10).
func TestTheWaitingVideoForEachLanguage(t *testing.T) {
	for l, want := range map[i18n.Lang]string{i18n.DE: "de", i18n.EN: "en", i18n.IT: "en"} {
		if got := videoLang(l); got != want {
			t.Errorf("%s: %q, want %q", l, got, want)
		}
	}
}
