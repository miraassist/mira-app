package weather

import (
	"testing"

	"github.com/miraassist/mira-app/internal/i18n"
)

// Italian writes the decimal comma, as German does (docs/spec/i18n.md, step 10).
func TestNumbersInItalian(t *testing.T) {
	for l, want := range map[i18n.Lang]string{i18n.IT: "2,5", i18n.DE: "2,5", i18n.EN: "2.5"} {
		if got := num(l, 2.5, 1); got != want {
			t.Errorf("%s: %q, want %q", l, got, want)
		}
	}
}
