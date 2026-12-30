package main

import (
	"context"
	"encoding/json"
	"log/slog"
	"testing"

	"github.com/miraassist/mira-app/internal/clock"
	"github.com/miraassist/mira-app/internal/config"
	"github.com/miraassist/mira-app/internal/ha/structure"
	"github.com/miraassist/mira-app/internal/hooks"
	"github.com/miraassist/mira-app/internal/i18n"
	"github.com/miraassist/mira-app/internal/prompt"
	"github.com/miraassist/mira-app/internal/skills"
	"github.com/miraassist/mira-app/internal/store"
	"github.com/miraassist/mira-app/internal/store/storetest"
	"github.com/miraassist/mira-app/internal/tools"
)

// FT-51 The bundled skills' addresses pass
func TestFT51_TheBundledSkillsAddressesPass(t *testing.T) {
	ctx := context.Background()
	loaded, problems := skills.Load([]string{"../../skills"}, map[string]map[string]any{
		"kochen": nil, "musikquiz": nil, "fussball": nil, "nachrichten": nil, "essensplan": nil})
	// The two cooking skills are never on together.
	mealie, more := skills.Load([]string{"../../skills"}, map[string]map[string]any{
		"kochen-mealie": {"url": "http://192.168.1.20:9925", "token": "t"}})
	if problems = append(problems, more...); len(problems) > 0 {
		t.Fatal(problems)
	}
	loaded = append(loaded, mealie...)
	st, err := store.Open(ctx, store.Options{Path: storetest.Path(t), Clock: clock.Real().Now})
	if err != nil {
		t.Fatal(err)
	}
	defer st.Close()
	a := &app{cfg: config.Default(), log: slog.New(slog.DiscardHandler), store: st, skills: &skills.Set{Skills: loaded}}
	guard := tools.NewGuard(i18n.DE, config.Default().Security, st, func() structure.Snapshot { return structure.Snapshot{} },
		hooks.Load("", i18n.DE, nil), tools.WithSkillServers(a.skillServers))
	page := tools.Spec{ToolDef: prompt.ToolDef{Name: "web_page"}, Internal: true, ReadOnly: true, Loads: tools.Loads{Arg: "url"}}
	card := tools.Spec{ToolDef: prompt.ToolDef{Name: "display_card"}, Internal: true, Loads: tools.Loads{Arg: "picture", Device: true}}
	for _, c := range []struct {
		skill, address string
		spec           tools.Spec
		// described: the description names the server, open or not.
		described bool
	}{
		{"kochen", "https://api.chefkoch.de/v2/recipes?query=pfannkuchen&limit=2", page, true},
		{"kochen", "https://img.chefkoch-cdn.de/rezepte/1/bilder/2/crop-960x540/kakao.jpg", card, false},
		{"musikquiz", "https://api.deezer.com/track/664107", page, false},
		{"musikquiz", "https://musicbrainz.org/ws/2/isrc/NOARM8400001?fmt=json", page, false},
		{"fussball", "https://api.openligadb.de/getbltable/bl1/2026", page, false},
		{"nachrichten", "https://www.tagesschau.de/inland", page, false},
		{"essensplan", "https://www.chefkoch.de/rezepte/1/kakao.html", page, false},
		{"kochen-mealie", "http://192.168.1.20:9925/api/media/recipes/1/images/min-original.webp", card, false},
	} {
		raw, _ := json.Marshal(map[string]string{c.spec.Loads.Arg: c.address})
		check := func(session string) tools.Outcome {
			return guard.Check(ctx, &tools.TurnState{SessionKey: session, ForeignBefore: true}, c.spec, raw).Outcome
		}
		if _, err := st.UpsertSession(ctx, store.Session{Key: c.skill, Channel: "voice"}, 0); err != nil {
			t.Fatal(err)
		}
		if err := st.AddSessionSkill(ctx, c.skill, c.skill); err != nil {
			t.Fatal(err)
		}
		if got := check(c.skill); got != tools.Allow {
			t.Errorf("%s: %s is %v", c.skill, c.address, got)
		}
		if got := check("none"); (got == tools.Allow) != c.described {
			t.Errorf("%s: %s is %v without the skill", c.skill, c.address, got)
		}
		// A helper's run has its own skills.
		run := &tools.TurnState{SessionKey: "none", ForeignBefore: true, ByRights: true, Skills: []string{c.skill}}
		if got := guard.Check(ctx, run, c.spec, raw).Outcome; got != tools.Allow {
			t.Errorf("%s in a run: %v", c.skill, got)
		}
	}
}
