package skills

import (
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"gopkg.in/yaml.v3"

	"github.com/miraassist/mira-app/internal/i18n"
)

// everything is a skill with one of every text a translation can carry
// (docs/spec/i18n.md, step 1).
const everything = `---
name: alles
description: Alles auf Deutsch.
metadata:
  mira:
    label: Alles
    settings:
      calendar: { label: Kalender, description: "Der Kalender, z. B. calendar.abfuhr" }
      colourless: { label: Ohne Farbe, description: Bleibt deutsch. }
    jobs:
      abfuhr:
        label: Müllabfuhr
        description: Erinnerung an die Abfuhr
        task: Prüfe den Kalender {{calendar}} für {{tag}}.
        parameters:
          tag: { label: Tag, description: Welcher Tag }
        first:
          - { name: abfuhr, cron: "0 18 * * *", parameters: { tag: morgen } }
    target:
      fields:
        - { name: title, description: Der Titel }
        - { name: start, description: Der Beginn }
      finish: memory.save
    agents:
      helfer:
        description: Hilft im Kalender {{calendar}}.
        instructions: Antworte kurz.
    mcp:
      url: https://example.org/mcp
      tools: [status, login_start]
      setup:
        - { tool: login_start, label: Anmelden, description: Meldet an. }
    automations:
      - id: nachts
        blueprint: zu_ruhig.yaml
        alias: Nachts in {{calendar}}
        description: Läuft nachts.
---
Die Anleitung für {{calendar}}.
`

const everythingEN = `---
label: Everything
description: Everything in English.
settings:
  calendar: { label: Calendar, description: "The calendar, e.g. calendar.waste" }
jobs:
  abfuhr:
    label: Waste collection
    description: Reminder about the collection
    task: Check the calendar {{calendar}} for {{tag}}.
    parameters:
      tag: { label: Day, description: Which day }
target:
  fields:
    start: { description: The start }
agents:
  helfer: { description: "Helps in the calendar {{calendar}}.", instructions: Answer briefly. }
mcp:
  setup:
    login_start: { label: Log in, description: Logs in. }
automations:
  nachts: { alias: "At night in {{calendar}}", description: Runs at night. }
tools:
  search:
    description: Searches the list.
    args:
      query: What to look for.
---
The guide for {{calendar}}.
`

const everythingStar = `
def search(query, limit = 5):
    """Sucht in der Liste.

    Args:
      query (str): Wonach gesucht wird.
      limit (int): Höchstens so viele.
    """
    return query
`

func writeEverything(t *testing.T, en string) string {
	t.Helper()
	dir := filepath.Join(t.TempDir(), "alles")
	files := map[string]string{
		"SKILL.md":                 everything,
		"blueprints/zu_ruhig.yaml": "blueprint:\n  name: Zu ruhig\n  domain: automation\n  description: \"mira-version: 1\"\n",
		"tools.star":               everythingStar,
	}
	if en != "" {
		files["SKILL.en.md"] = en
	}
	writeFiles(t, dir, files)
	return dir
}

func loadEverything(t *testing.T, en string) (Skill, *Problem) {
	t.Helper()
	return loadDir(writeEverything(t, en), map[string]any{"calendar": "calendar.waste"})
}

// LG-01 A translation gives every text of a skill.
func TestLG01_ATranslationGivesEveryTextOfASkill(t *testing.T) {
	sk, p := loadEverything(t, everythingEN)
	if p != nil {
		t.Fatalf("problem: %v", p)
	}
	check := func(what, got, want string) {
		t.Helper()
		if got != want {
			t.Errorf("%s: %q, want %q", what, got, want)
		}
	}
	for _, c := range []struct {
		l                                                      i18n.Lang
		label, desc, guide, setting, settingDesc, job, jobDesc string
		task, param, field, agent, instr, setup, alias, tool   string
	}{
		{i18n.EN, "Everything", "Everything in English.", "The guide for calendar.waste.", "Calendar",
			"The calendar, e.g. calendar.waste", "Waste collection", "Reminder about the collection",
			"Check the calendar calendar.waste for morgen.", "Day", "The start", "Helps in the calendar calendar.waste.",
			"Answer briefly.", "Log in", "At night in calendar.waste", "Searches the list."},
		{i18n.DE, "Alles", "Alles auf Deutsch.", "Die Anleitung für calendar.waste.", "Kalender",
			"Der Kalender, z. B. calendar.abfuhr", "Müllabfuhr", "Erinnerung an die Abfuhr",
			"Prüfe den Kalender calendar.waste für morgen.", "Tag", "Der Beginn", "Hilft im Kalender calendar.waste.",
			"Antworte kurz.", "Anmelden", "Nachts in calendar.waste", "Sucht in der Liste."},
	} {
		l := string(c.l) + " "
		check(l+"label", sk.LabelIn(c.l), c.label)
		check(l+"description", sk.DescriptionIn(c.l), c.desc)
		check(l+"guide", sk.BodyIn(c.l), c.guide)
		check(l+"setting", sk.SettingIn(c.l, "calendar").Label, c.setting)
		check(l+"setting's description", sk.SettingIn(c.l, "calendar").Description, c.settingDesc)
		tpl, _ := sk.TemplateIn(c.l, "abfuhr")
		check(l+"job", tpl.Label, c.job)
		check(l+"job's description", tpl.Description, c.jobDesc)
		check(l+"parameter", tpl.Parameters["tag"].Label, c.param)
		check(l+"task", sk.Schedules[0].TaskIn(c.l), c.task)
		check(l+"field", sk.TargetIn(c.l).Fields[1].Description, c.field)
		a, _ := sk.AgentIn(c.l, "helfer")
		check(l+"agent", a.Description, c.agent)
		check(l+"instructions", a.Instructions, c.instr)
		check(l+"setup", sk.SetupIn(c.l)[0].Label, c.setup)
		check(l+"alias", sk.AutomationsIn(c.l)[0].Alias, c.alias)
		tool, _ := sk.ToolIn(c.l, "search")
		check(l+"tool", tool.Description, c.tool)
	}
	// The skill's own texts are untouched by a translation read in another
	// language.
	if sk.Target.Fields[1].Description != "Der Beginn" || sk.Settings["calendar"].Label != "Kalender" {
		t.Errorf("own texts changed: %+v %+v", sk.Target.Fields, sk.Settings["calendar"])
	}
}

// LG-02 A text the translation leaves out keeps the skill's own.
func TestLG02_ATextTheTranslationLeavesOutKeepsTheSkillsOwn(t *testing.T) {
	sk, p := loadEverything(t, "---\ndescription: Everything.\nsettings:\n  calendar: { label: Calendar }\n---\n")
	if p != nil {
		t.Fatalf("problem: %v", p)
	}
	if got := sk.SettingIn(i18n.EN, "calendar"); got.Label != "Calendar" || got.Description != "Der Kalender, z. B. calendar.abfuhr" {
		t.Errorf("setting: %+v", got)
	}
	if got := sk.SettingIn(i18n.EN, "colourless").Label; got != "Ohne Farbe" {
		t.Errorf("a setting the translation leaves out: %q", got)
	}
	// An empty body keeps the skill's guide.
	if got := sk.BodyIn(i18n.EN); got != "Die Anleitung für calendar.waste." {
		t.Errorf("guide: %q", got)
	}
}

// LG-03 Placeholders are filled in a translation.
func TestLG03_PlaceholdersAreFilledInATranslation(t *testing.T) {
	sk, p := loadEverything(t, everythingEN)
	if p != nil {
		t.Fatalf("problem: %v", p)
	}
	if got := sk.Schedules[0].TaskIn(i18n.EN); !strings.Contains(got, "calendar.waste") || strings.Contains(got, "{{") {
		t.Errorf("task: %q", got)
	}
	a, _ := sk.AgentIn(i18n.EN, "helfer")
	if !strings.Contains(a.Description, "calendar.waste") {
		t.Errorf("agent: %q", a.Description)
	}
}

// LG-04 A key the skill does not have is a problem.
func TestLG04_AKeyTheSkillDoesNotHaveIsAProblem(t *testing.T) {
	for key, en := range map[string]string{
		"settings.colour":          "settings:\n  colour: { label: Colour }\n",
		"jobs.morning":             "jobs:\n  morning: { label: Morning }\n",
		"jobs.abfuhr.parameters.x": "jobs:\n  abfuhr:\n    parameters:\n      x: { label: X }\n",
		"target.fields.end":        "target:\n  fields:\n    end: { description: End }\n",
		"agents.other":             "agents:\n  other: { description: Other }\n",
		"mcp.setup.status":         "mcp:\n  setup:\n    status: { label: Status }\n",
		"automations.morgens":      "automations:\n  morgens: { alias: Mornings }\n",
		"scripts.nachts":           "scripts:\n  nachts: { alias: Nights }\n",
		"tools.find":               "tools:\n  find: { description: Finds. }\n",
		"inbox":                    "inbox:\n  extract: Read it.\n",
		"settings.data":            "settings:\n  data: { label: Data }\n",
		"something":                "something: else\n",
	} {
		_, p := loadEverything(t, "---\n"+en+"---\n")
		if p == nil || p.kind != kindTranslationUnknown || p.args[0] != "SKILL.en.md" || p.args[1] != key {
			t.Errorf("%s: %+v", key, p)
		}
	}
	_, p := loadEverything(t, "---\nsettings:\n  colour: { label: Colour }\n---\n")
	if text := p.Text(i18n.EN); !strings.Contains(text, "SKILL.en.md") || !strings.Contains(text, "settings.colour") {
		t.Errorf("text: %q", text)
	}
}

// LG-05 A key that is no text is a problem.
func TestLG05_AKeyThatIsNoTextIsAProblem(t *testing.T) {
	for key, en := range map[string]string{
		"jobs.abfuhr.cron":           "jobs:\n  abfuhr: { cron: \"0 7 * * *\" }\n",
		"settings.calendar.required": "settings:\n  calendar: { required: false }\n",
		"category":                   "category: Home\n",
		"countries":                  "countries: [GB]\n",
		"description":                "description: [a, b]\n",
		"target.finish":              "target:\n  finish: memory.save\n",
		"tools.search.args":          "tools:\n  search: { args: [query] }\n",
	} {
		_, p := loadEverything(t, "---\n"+en+"---\n")
		if p == nil || p.kind != kindTranslationNoText || p.args[0] != "SKILL.en.md" || p.args[1] != key {
			t.Errorf("%s: %+v", key, p)
		}
	}
}

// LG-06 Fields are named by their name.
func TestLG06_FieldsAreNamedByTheirName(t *testing.T) {
	sk, p := loadEverything(t, "---\ntarget:\n  fields:\n    start: { description: The start }\n---\n")
	if p != nil {
		t.Fatalf("problem: %v", p)
	}
	fields := sk.TargetIn(i18n.EN).Fields
	if fields[0].Name != "title" || fields[0].Description != "Der Titel" || fields[1].Description != "The start" {
		t.Errorf("fields: %+v", fields)
	}
}

// LG-07 A Starlark tool's texts come from the translation, its names and
// types from the docstring.
func TestLG07_AStarlarkToolsTextsComeFromTheTranslation(t *testing.T) {
	sk, p := loadEverything(t, everythingEN)
	if p != nil {
		t.Fatalf("problem: %v", p)
	}
	tool, ok := sk.ToolIn(i18n.EN, "search")
	if !ok || tool.Description != "Searches the list." {
		t.Fatalf("tool: %+v", tool)
	}
	var schema struct {
		Properties map[string]struct {
			Type        string `json:"type"`
			Description string `json:"description"`
			Default     any    `json:"default"`
		} `json:"properties"`
		Required []string `json:"required"`
	}
	if err := json.Unmarshal([]byte(tool.Schema), &schema); err != nil {
		t.Fatal(err)
	}
	q, l := schema.Properties["query"], schema.Properties["limit"]
	if q.Type != "string" || q.Description != "What to look for." || len(schema.Required) != 1 || schema.Required[0] != "query" {
		t.Errorf("query: %+v %v", q, schema.Required)
	}
	// An argument the translation leaves out keeps the docstring's text.
	if l.Type != "integer" || l.Description != "Höchstens so viele." || l.Default != float64(5) {
		t.Errorf("limit: %+v", l)
	}
	own, _ := sk.ToolIn(i18n.DE, "search")
	if own.Description != "Sucht in der Liste." {
		t.Errorf("own: %q", own.Description)
	}
}

// LG-08 An argument the docstring does not have is a problem.
func TestLG08_AnArgumentTheDocstringDoesNotHaveIsAProblem(t *testing.T) {
	_, p := loadEverything(t, "---\ntools:\n  search:\n    args:\n      limitless: More.\n---\n")
	if p == nil || p.kind != kindTranslationUnknown || p.args[1] != "tools.search.args.limitless" {
		t.Errorf("problem: %+v", p)
	}
}

// bundled loads every skill that comes with Mira, its required settings given
// a value that fits them.
func bundled(t *testing.T) []Skill {
	t.Helper()
	entries, err := os.ReadDir("../../skills")
	if err != nil {
		t.Fatal(err)
	}
	var out []Skill
	for _, e := range entries {
		if !e.IsDir() {
			continue
		}
		raw, err := os.ReadFile(filepath.Join("../../skills", e.Name(), "SKILL.md"))
		if err != nil {
			t.Fatal(err)
		}
		fm, _, p := split(raw)
		if p != nil {
			t.Fatalf("%s: %v", e.Name(), p)
		}
		var meta frontmatter
		if err := yaml.Unmarshal(fm, &meta); err != nil {
			t.Fatal(err)
		}
		values := map[string]any{}
		for name, d := range meta.Metadata.Mira.Settings {
			if d.Required {
				values[name] = "https://example.org/x"
			}
		}
		sk, p := loadDir(filepath.Join("../../skills", e.Name()), values)
		if p != nil {
			t.Errorf("%s does not load: %s", e.Name(), p.Text(i18n.EN))
			continue
		}
		out = append(out, sk)
	}
	if len(out) < 40 {
		t.Fatalf("only %d bundled skills", len(out))
	}
	return out
}

// LG-09 Every bundled skill is complete in English.
func TestLG09_EveryBundledSkillIsCompleteInEnglish(t *testing.T) {
	for _, sk := range bundled(t) {
		if missing := sk.MissingIn(i18n.EN); len(missing) > 0 {
			t.Errorf("%s: SKILL.en.md lacks %s", sk.Name, strings.Join(missing, ", "))
		}
	}
}

// LG-10 Every bundled skill and job template has a display name.
func TestLG10_EveryBundledSkillAndJobTemplateHasADisplayName(t *testing.T) {
	for _, sk := range bundled(t) {
		for _, l := range []i18n.Lang{i18n.DE, i18n.EN} {
			if sk.LabelIn(l) == "" {
				t.Errorf("%s: no display name in %s", sk.Name, l)
			}
			for _, tpl := range sk.Templates {
				x, _ := sk.TemplateIn(l, tpl.Key)
				if x.Label == "" {
					t.Errorf("%s: the job template %s has no display name in %s", sk.Name, tpl.Key, l)
				}
			}
		}
	}
}

// LG-11 Mira knows the categories' names.
func TestLG11_MiraKnowsTheCategoriesNames(t *testing.T) {
	seen := map[string]bool{}
	for _, sk := range bundled(t) {
		if sk.Category == "" {
			t.Errorf("%s has no category", sk.Name)
		}
		seen[sk.Category] = true
	}
	if len(seen) != 7 {
		t.Errorf("%d categories: %v", len(seen), seen)
	}
	for c := range seen {
		for _, l := range i18n.All {
			if categoryNames[c][l] == "" {
				t.Errorf("the category %q has no name in %s", c, l)
			}
		}
	}
	if CategoryName("Haus und Geräte", i18n.EN) != "Home and devices" || CategoryName("Garten", i18n.EN) != "Garten" {
		t.Errorf("names: %q %q", CategoryName("Haus und Geräte", i18n.EN), CategoryName("Garten", i18n.EN))
	}
}
