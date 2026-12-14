package when

import (
	"errors"
	"strings"
	"testing"

	"github.com/miraassist/mira-app/internal/i18n"
)

// LG-28 A day is given as an identifier.
func TestLG28_ADayIsGivenAsAnIdentifier(t *testing.T) {
	now, loc := tuesday(t) // Tuesday 2026-12-01
	wantDays(t, now, loc, map[string]string{"+1": "2026-12-02", "2026-12-15": "2026-12-15", "mon": "2026-12-07"})
}

// LG-29 A word where an identifier belongs is an error naming the forms.
func TestLG29_AWordWhereAnIdentifierBelongsIsAnErrorNamingTheForms(t *testing.T) {
	now, loc := tuesday(t)
	for _, word := range []string{"morgen", "tomorrow", "Freitag", "Friday", "nächsten Freitag", "heute"} {
		_, err := Day(word, now, loc)
		var e *Error
		if !errors.As(err, &e) {
			t.Errorf("%q: %v", word, err)
			continue
		}
		for _, l := range i18n.All {
			if msg := e.Message(l); !strings.Contains(msg, "+N") || !strings.Contains(msg, "mon") || !strings.Contains(msg, word) {
				t.Errorf("%s %q: %s", l, word, msg)
			}
		}
	}
	if _, err := Moment("morgen 07:30", now, loc); err == nil {
		t.Error("morgen 07:30 is read")
	}
}
