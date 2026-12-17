package main

import (
	"context"
	"errors"
	"strings"
	"testing"

	"github.com/miraassist/mira-app/internal/i18n"
	"github.com/miraassist/mira-app/internal/skills"
	"github.com/miraassist/mira-app/internal/store"
)

// takingSkills are the bundled skills that take a kind of message, started,
// with their kinds' takers set.
func takingSkills(t *testing.T) []skills.Skill {
	t.Helper()
	enabled := map[string]map[string]any{"termin": nil, "todo": nil, "anrufbeantworter": nil, "geraet-einbinden": nil, "fristen": nil}
	loaded, problems := skills.Load([]string{"../../skills"}, enabled)
	if len(problems) > 0 {
		t.Fatalf("problems: %v", problems)
	}
	takers, clash := kindTakers(loaded)
	if len(clash) > 0 || len(takers) != len(enabled) {
		t.Fatalf("takers %v, clash %v", takers, clash)
	}
	store.SetTakers(takers)
	return loaded
}

// MS-42 A skill that takes up a kind without its announce is a problem
// (docs/spec/messages.md, decisions 30 and 34); the shipped skills have
// theirs.
func TestMS42_ASkillThatTakesUpAKindWithoutItsAnnounceIsAProblem(t *testing.T) {
	loaded := takingSkills(t)
	a := &app{lang: i18n.DE, skills: &skills.Set{Skills: loaded}}
	for _, kind := range store.KindsWithSkill() {
		if text, err := a.kindInstruction(context.Background(), kind); err != nil || text == "" {
			t.Errorf("the shipped skill for %s: %q, %v", kind, text, err)
		}
	}
	if got := a.allProblems(); len(got) != 0 {
		t.Errorf("problems with the shipped skills: %+v", got)
	}

	// Given the skill geraet-einbinden has no announce
	for i, sk := range loaded {
		if sk.Name == "geraet-einbinden" {
			loaded[i].Announce = ""
		}
	}
	_, err := a.kindInstruction(context.Background(), store.KindDevice)
	if !errors.Is(err, errNoAnnounce) || !strings.Contains(err.Error(), "SKILL.md") {
		t.Errorf("err = %v", err)
	}
	// Then GET /v1/status names the skill's problem with the missing key announce
	got := a.allProblems()
	if len(got) != 1 || got[0].Source != "skill" || got[0].Name != "geraet-einbinden" || !strings.Contains(got[0].Text, "„announce“") {
		t.Errorf("problems = %+v", got)
	}
}

// MS-47 Every kind's instruction comes in Mira's language
// (docs/spec/messages.md, decision 34; issue #20: the English and Italian
// skills had no section "## Ansage", so no kind was announced there).
func TestMS47_EveryKindsInstructionComesInMirasLanguage(t *testing.T) {
	loaded := takingSkills(t)
	// Given each bundled skill that takes a kind
	begins := map[i18n.Lang]string{i18n.DE: "Eine Nachricht der Art `", i18n.EN: "A message of kind `", i18n.IT: "Un messaggio di tipo `"}
	for _, l := range i18n.All {
		want, ok := begins[l]
		if !ok {
			t.Fatalf("no beginning for %s: every language Mira speaks is checked", l)
		}
		// When Mira speaks German, English or Italian
		a := &app{lang: l, skills: &skills.Set{Skills: loaded}}
		for _, kind := range store.KindsWithSkill() {
			// Then the kind's instruction is the skill's announce in that language
			text, err := a.kindInstruction(context.Background(), kind)
			if err != nil || !strings.HasPrefix(text, want+kind+"`") {
				t.Errorf("%s, kind %s: %q, %v", l, kind, text, err)
			}
		}
		// And no skill has a problem for it
		if got := a.allProblems(); len(got) != 0 {
			t.Errorf("%s: problems %+v", l, got)
		}
	}
}
