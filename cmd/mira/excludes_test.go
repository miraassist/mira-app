package main

import (
	"context"
	"strings"
	"testing"

	"github.com/miraassist/mira-app/internal/skills"
	"github.com/miraassist/mira-app/internal/ui"
)

// ML-02 Switching one on while the other is on asks first: the page sends
// the other under switch_off (app.js, setOn), and the save switches both in
// one write; without it the save is refused.
func TestML02_SwitchingOneOnWhileTheOtherIsOnAsksFirst(t *testing.T) {
	a, e, path := editApp(t)
	ctx := context.Background()
	dir := t.TempDir()
	writeSkill(t, dir, "kochen", "---\nname: kochen\ndescription: Kochen.\n---\nKochen.\n")
	writeSkill(t, dir, "kochen-mealie", "---\nname: kochen-mealie\ndescription: Kochen mit Mealie.\nmetadata:\n  mira:\n    excludes: [kochen]\n---\nK.\n")
	a.cfg.Skills.Dirs = []string{dir}
	a.skillRoots = skills.Roots(a.cfg.Skills.Dirs)
	// Given kochen is on (one of Mira's own, on without a line)
	// When kochen-mealie is switched on without switching kochen off
	err := e.SaveSkill(ctx, "kochen-mealie", ui.SkillEdit{Enabled: true})
	// Then the save is refused, naming kochen, and nothing is written
	if err == nil || !strings.Contains(err.Error(), "„kochen“ ist an") {
		t.Fatalf("err %v", err)
	}
	if strings.Contains(read(t, path), "kochen") {
		t.Fatalf("written:\n%s", read(t, path))
	}
	// And on yes mira.yaml has kochen off and kochen-mealie on, written once
	if err := e.SaveSkill(ctx, "kochen-mealie", ui.SkillEdit{Enabled: true, SwitchOff: []string{"kochen"}}); err != nil {
		t.Fatal(err)
	}
	out := read(t, path)
	if !strings.Contains(out, "kochen:\n    enabled: false") {
		t.Errorf("kochen not off:\n%s", out)
	}
	if !strings.Contains(out, "kochen-mealie: {}") {
		t.Errorf("kochen-mealie not on:\n%s", out)
	}
	// A skill that is no partner is not switched off with it.
	if err := e.SaveSkill(ctx, "kochen-mealie", ui.SkillEdit{Enabled: true, SwitchOff: []string{"wetter"}}); err == nil {
		t.Error("a skill that is no partner was switched off")
	}
	// ML-03: the other way round the same holds.
	if err := e.SaveSkill(ctx, "kochen", ui.SkillEdit{Enabled: true}); err == nil || !strings.Contains(err.Error(), "„kochen-mealie“ ist an") {
		t.Errorf("kochen on: %v", err)
	}
	// The page's list names the partner of each, on or not.
	c := a.catalog(ctx)
	for _, s := range c.Skills {
		if s.Name == "kochen-mealie" && (len(s.Excludes) != 1 || s.Excludes[0] != "kochen") {
			t.Errorf("catalog %+v", s)
		}
	}
}

// ML-18 A skill with a target and tools in tools.star can be opened before
// its thread: its tools come with skill_open, as kochen's rezept does.
func TestML18_ATargetSkillWithStarlarkToolsCanBeOpened(t *testing.T) {
	loaded, problems := skills.Load([]string{"../../skills"}, map[string]map[string]any{
		"kochen-mealie": {"url": "http://mealie.example", "token": "abc"}, "quiz": {}})
	if len(problems) != 0 || len(loaded) != 2 {
		t.Fatalf("problems %v", problems)
	}
	bound := boundSkills(nil, loaded)
	if !bound["kochen-mealie"] || bound["quiz"] {
		t.Errorf("bound %v", bound)
	}
}
