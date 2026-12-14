package tasks

import (
	"context"
	"fmt"
	"strings"
	"testing"

	"github.com/miraassist/mira-app/internal/i18n"
)

// LG-26 Without a turn the house's language holds.
func TestLG26_WithoutATurnTheHousesLanguageHolds(t *testing.T) {
	for _, house := range []i18n.Lang{i18n.EN, i18n.DE} {
		e := setup(t) // Mira started in German.
		e.m.opts.HouseLang = func(context.Context) i18n.Lang { return house }
		e.model.answers = []string{`{"importance":0,"spoken":"","details":""}`}
		off := false
		if _, err := e.m.Assess(context.Background(), Request{Goal: "Water", Notify: &off}); err != nil {
			t.Fatal(err)
		}
		want := strings.TrimSpace(fmt.Sprintf(i18n.Pick(catalog, house).secGoal, "Water"))
		if prompt := e.model.instructions[0]; !strings.Contains(prompt, want) {
			t.Errorf("%s: the prompt lacks %q:\n%s", house, want, prompt)
		}
	}
	if i18n.Pick(catalog, i18n.EN).secGoal == i18n.Pick(catalog, i18n.DE).secGoal {
		t.Fatal("the test needs different texts")
	}
}
