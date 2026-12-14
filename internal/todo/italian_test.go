package todo

import (
	"testing"
	"time"

	"github.com/miraassist/mira-app/internal/i18n"
)

// An Italian short date has its weekday and day/month (docs/spec/i18n.md,
// step 10): the Italian long date has no comma to cut at.
func TestShortDateInItalian(t *testing.T) {
	d := time.Date(2026, 12, 14, 0, 0, 0, 0, time.UTC)
	for l, want := range map[i18n.Lang]string{i18n.IT: "lunedì 14/12", i18n.DE: "Montag 14.12.", i18n.EN: "Monday 14 Dec"} {
		if got := shortDate(l, d); got != want {
			t.Errorf("%s: %q, want %q", l, got, want)
		}
	}
}
