package main

import (
	"context"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"github.com/miraassist/mira-app/internal/config"
	"github.com/miraassist/mira-app/internal/i18n"
	"github.com/miraassist/mira-app/internal/skills"
	"github.com/miraassist/mira-app/internal/testsupport/logcap"
	"github.com/miraassist/mira-app/internal/ui"
)

// pageSkill is a skill with texts of every kind the page shows
// (docs/spec/i18n.md, step 3).
const pageSkill = `---
name: abfall
description: Abfuhrtermine.
metadata:
  mira:
    label: Müllabfuhr
    category: Haus und Geräte
    settings:
      calendar: { label: Kalender, description: Der Kalender }
    jobs:
      abfuhr:
        label: Müllabfuhr
        description: Erinnerung an die Abfuhr
        parameters:
          tag: { label: Tag, description: Welcher Tag }
        task: Prüfe {{tag}}.
        first:
          - { name: abfuhr, cron: "0 18 * * *", parameters: { tag: morgen } }
    target:
      fields:
        - { name: title, description: Der Titel }
      finish: memory.save
    mcp:
      url: https://example.org/mcp
      tools: [login_start]
      setup:
        - { tool: login_start, label: Anmelden, description: Meldet an. }
---
Die Anleitung.
`

const pageSkillEN = `---
label: Waste collection
description: Collection dates.
settings:
  calendar: { label: Calendar, description: The calendar }
jobs:
  abfuhr:
    label: Waste collection
    description: Reminder about the collection
    task: Check {{tag}}.
    parameters:
      tag: { label: Day, description: Which day }
target:
  fields:
    title: { description: The title }
mcp:
  setup:
    login_start: { label: Log in, description: Logs in. }
---
The guide.
`

// pageApp is an app with the skill abfall loaded from a folder with its
// translation (none when en is empty), and a job "abends" the user made.
func pageApp(t *testing.T, en string, jobs map[string]any) (*app, skills.Skill) {
	t.Helper()
	a, _, _ := editApp(t)
	dir := t.TempDir()
	writeSkill(t, dir, "abfall", pageSkill)
	if en != "" {
		if err := os.WriteFile(filepath.Join(dir, "abfall", "SKILL.en.md"), []byte(en), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	a.cfg.Skills.Dirs = []string{dir}
	values := map[string]any{}
	if jobs != nil {
		values["jobs"] = jobs
	}
	loaded, problems := skills.Load([]string{dir}, map[string]map[string]any{"abfall": values})
	if len(problems) > 0 {
		t.Fatal(problems)
	}
	a.skills = &skills.Set{Skills: loaded}
	a.skillsOn = loaded
	a.runner = &skills.Runner{Set: a.skills, Store: a.store, Logger: a.log}
	return a, loaded[0]
}

// LG-12 The page reads the skills in its language.
func TestLG12_ThePageReadsTheSkillsInItsLanguage(t *testing.T) {
	a, sk := pageApp(t, pageSkillEN, nil)
	card := a.skillInfo(sk, i18n.EN)
	if card.Label != "Waste collection" || card.Description != "Collection dates." || card.Guide != "The guide." {
		t.Errorf("head: %q %q %q", card.Label, card.Description, card.Guide)
	}
	if s := card.Settings[0]; s.Label != "Calendar" || s.Description != "The calendar" {
		t.Errorf("setting: %+v", s)
	}
	if tpl := card.Templates[0]; tpl.Label != "Waste collection" || tpl.Description != "Reminder about the collection" ||
		tpl.Parameters[0].Label != "Day" || tpl.Parameters[0].Description != "Which day" {
		t.Errorf("template: %+v", tpl)
	}
	if f := card.Target.Fields[0]; f.Description != "The title" {
		t.Errorf("field: %+v", f)
	}
	if st := card.Setup[0]; st.Label != "Log in" || st.Description != "Logs in." {
		t.Errorf("setup: %+v", st)
	}
	if j := card.Jobs[0]; j.Description != "Reminder about the collection" {
		t.Errorf("job: %+v", j)
	}
	// The whole catalog takes the page's language from the request's context.
	c := a.catalog(i18n.WithLang(context.Background(), i18n.EN))
	if len(c.Skills) != 1 || c.Skills[0].Label != "Waste collection" {
		t.Errorf("catalog: %+v", c.Skills)
	}
}

// LG-13 The skill's display name is the card's title.
func TestLG13_TheSkillsDisplayNameIsTheCardsTitle(t *testing.T) {
	a, sk := pageApp(t, pageSkillEN, nil)
	card := a.skillInfo(sk, i18n.DE)
	if card.Name != "abfall" || card.Label != "Müllabfuhr" {
		t.Errorf("card: %q %q", card.Name, card.Label)
	}
}

// LG-14 A job made from a template shows the template's display name.
func TestLG14_AJobMadeFromATemplateShowsTheTemplatesDisplayName(t *testing.T) {
	a, sk := pageApp(t, pageSkillEN, nil)
	card := a.skillInfo(sk, i18n.EN)
	if len(card.Jobs) != 1 || card.Jobs[0].Name != "abfuhr" || card.Jobs[0].Title != "Waste collection" {
		t.Errorf("jobs: %+v", card.Jobs)
	}
	items, err := schedules{a}.List(i18n.WithLang(context.Background(), i18n.EN))
	if err != nil {
		t.Fatal(err)
	}
	i := slices.IndexFunc(items, func(it ui.ScheduleItem) bool { return it.Skill == "abfall" })
	if i < 0 || items[i].Title != "Waste collection" || items[i].Description != "Reminder about the collection" {
		t.Errorf("schedules: %+v", items)
	}
}

// LG-15 A job the user named shows that name.
func TestLG15_AJobTheUserNamedShowsThatName(t *testing.T) {
	a, sk := pageApp(t, pageSkillEN, map[string]any{"abends": map[string]any{"template": "abfuhr", "cron": "0 19 * * *", "tag": "heute"}})
	card := a.skillInfo(sk, i18n.EN)
	if len(card.Jobs) != 1 || card.Jobs[0].Title != "abends" {
		t.Errorf("jobs: %+v", card.Jobs)
	}
}

// LG-16 A category's heading comes from Mira's list.
func TestLG16_ACategorysHeadingComesFromMirasList(t *testing.T) {
	a, sk := pageApp(t, pageSkillEN, nil)
	if got := a.skillInfo(sk, i18n.EN).CategoryName; got != "Home and devices" {
		t.Errorf("known: %q", got)
	}
	sk.Category = "Garten"
	if got := a.skillInfo(sk, i18n.EN).CategoryName; got != "Garten" {
		t.Errorf("unknown: %q", got)
	}
}

// LG-17 The card names the languages and a partial translation.
func TestLG17_TheCardNamesTheLanguagesAndAPartialTranslation(t *testing.T) {
	a, sk := pageApp(t, "---\ndescription: Collection dates.\n---\n", nil)
	card := a.skillInfo(sk, i18n.DE)
	if !slices.Equal(card.Languages, []string{"de", "en"}) || !slices.Equal(card.Partial, []string{"en"}) {
		t.Errorf("languages %v, partial %v", card.Languages, card.Partial)
	}
	a, sk = pageApp(t, pageSkillEN, nil)
	if card := a.skillInfo(sk, i18n.DE); len(card.Partial) != 0 {
		t.Errorf("a complete translation is partial: %v", card.Partial)
	}
}

// LG-18 A language Mira does not speak gives the skill's own texts.
func TestLG18_ALanguageMiraDoesNotSpeakGivesTheSkillsOwnTexts(t *testing.T) {
	a, _ := pageApp(t, pageSkillEN, nil)
	// The page's handler puts no language into the context for "fr"
	// (internal/ui, pageLang); the catalog then has the skill's own texts.
	c := a.catalog(context.Background())
	if len(c.Skills) != 1 || c.Skills[0].Label != "Müllabfuhr" || c.Skills[0].Description != "Abfuhrtermine." ||
		c.Skills[0].CategoryName != "Haus und Geräte" {
		t.Errorf("catalog: %+v", c.Skills)
	}
}

// countrySkill is the skill abfall bound to Germany.
func countrySkill(t *testing.T, house string) (ui.SkillInfo, ui.SkillInfo) {
	t.Helper()
	a, _, _ := editApp(t)
	dir := t.TempDir()
	writeSkill(t, dir, "ferien", "---\nname: ferien\ndescription: Ferien.\nmetadata:\n  mira:\n    countries: [DE]\n---\nx\n")
	writeSkill(t, dir, "witz", "---\nname: witz\ndescription: Witze.\n---\nx\n")
	a.cfg.Skills.Dirs = []string{dir}
	a.country = house
	loaded, problems := skills.Load([]string{dir}, map[string]map[string]any{"ferien": nil, "witz": nil})
	if len(problems) > 0 {
		t.Fatal(problems)
	}
	return a.skillInfo(loaded[0], i18n.DE), a.skillInfo(loaded[1], i18n.EN)
}

// LG-40 A skill bound to another country is marked.
func TestLG40_ASkillBoundToAnotherCountryIsMarked(t *testing.T) {
	ferien, witz := countrySkill(t, "AT")
	if ferien.OnlyFor != "Deutschland" || ferien.State != "active" {
		t.Errorf("ferien: %q %s", ferien.OnlyFor, ferien.State)
	}
	if witz.OnlyFor != "" {
		t.Errorf("a skill without countries is marked: %q", witz.OnlyFor)
	}
	if skills.OnlyFor([]string{"DE"}, "AT", i18n.EN) != "Germany" {
		t.Error("not in English")
	}
}

// LG-41 A skill of the house's country is not marked.
func TestLG41_ASkillOfTheHousesCountryIsNotMarked(t *testing.T) {
	if ferien, _ := countrySkill(t, "DE"); ferien.OnlyFor != "" {
		t.Errorf("ferien: %q", ferien.OnlyFor)
	}
}

// LG-43 Without a country no skill is marked.
func TestLG43_WithoutACountryNoSkillIsMarked(t *testing.T) {
	if ferien, _ := countrySkill(t, ""); ferien.OnlyFor != "" {
		t.Errorf("ferien: %q", ferien.OnlyFor)
	}
	for body, why := range map[string]string{`{"country": "Germany"}`: "no code of two letters", `{"country": null}`: "no code of two letters",
		`not json`: "could not read Home Assistant's country"} {
		srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) { w.Write([]byte(body)) }))
		log, lines := logcap.Logger()
		if got, _ := haCountry(context.Background(), config.HA{URL: srv.URL, Token: "t"}, log); got != "" || !strings.Contains(lines.String(), why) {
			t.Errorf("%s: %q, log %s", body, got, lines.String())
		}
		srv.Close()
	}
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) { w.Write([]byte(`{"country": "at"}`)) }))
	defer srv.Close()
	log, _ := logcap.Logger()
	if got, _ := haCountry(context.Background(), config.HA{URL: srv.URL, Token: "t"}, log); got != "AT" {
		t.Errorf("at: %q", got)
	}
}

// LG-47 A skill's chapter is shown with the title of the guide the page
// shows (docs/spec/i18n.md, decision 23): Italian is shown the English guide.
func TestLG47_ASkillsChapterIsShownWithTheTitleOfTheShownGuide(t *testing.T) {
	a, _, _ := editApp(t)
	// Given the skill kochen with chapter cooking
	loaded, problems := skills.Load([]string{"../../skills"}, map[string]map[string]any{"kochen": nil})
	if len(problems) > 0 || len(loaded) != 1 || loaded[0].Chapter != "cooking" {
		t.Fatalf("kochen: %+v %v", loaded, problems)
	}
	a.skills = &skills.Set{Skills: loaded}
	a.runner = &skills.Runner{Set: a.skills, Store: a.store, Logger: a.log}
	// When the page asks for the skills in Italian
	// Then the skill's chapter is cooking with the title of the English guide's heading
	for l, want := range map[i18n.Lang]string{i18n.IT: "Cooking and baking", i18n.EN: "Cooking and baking", i18n.DE: "Kochen und Backen"} {
		if card := a.skillInfo(loaded[0], l); card.Chapter != "cooking" || card.ChapterTitle != want {
			t.Errorf("%s: %q %q", l, card.Chapter, card.ChapterTitle)
		}
	}
	// A key the guide does not have gives no link.
	if key, title := a.chapter("no-such-chapter", i18n.DE); key != "" || title != "" {
		t.Errorf("unknown key: %q %q", key, title)
	}
}
