package skills_test

import (
	"context"
	"encoding/json"
	"errors"
	"os"
	"strings"
	"testing"
	"time"

	"github.com/miraassist/mira-app/internal/skills"
	"github.com/miraassist/mira-app/internal/startools"
	"github.com/miraassist/mira-app/internal/tools"
)

// The skill briefing's day overview (docs/spec/day-overview.md, steps 3 and 4).

// dayReader answers Mira's tools for briefing__tag: each call is kept with
// its arguments and turn; failing names a tool that fails.
type dayReader struct {
	calls   []string
	turns   []startools.Turn
	failing map[string]bool
	asked   int
	// speaker is Anna as Speaker gives her; nil: one own calendar and list.
	speaker *startools.Speaker
}

func (r *dayReader) ReadTool(_ context.Context, name string, args json.RawMessage, turn startools.Turn) (string, bool, error) {
	r.calls = append(r.calls, name+" "+string(args))
	r.turns = append(r.turns, turn)
	if r.failing[name] {
		return "", true, errors.New(name + " is down")
	}
	return "<" + name + ">", false, nil
}

func (r *dayReader) Speaker(_ context.Context, person string) startools.Speaker {
	r.asked++
	if person != "anna" {
		return startools.Speaker{}
	}
	if r.speaker != nil {
		return *r.speaker
	}
	return startools.Speaker{Person: "Anna", Login: "anna", Calendar: "Anna", Parcels: "Pakete anna", List: "Anna",
		Calendars: []string{"Anna"}, Lists: []string{"Anna"}}
}

// briefingTag is the shipped skill's briefing__tag with the setting kalender.
func briefingTag(t *testing.T, kalender string, r *dayReader) tools.InternalTool {
	t.Helper()
	loaded, problems := skills.Load([]string{"../../skills"}, map[string]map[string]any{"briefing": {"kalender": kalender}})
	if len(problems) != 0 || len(loaded) != 1 {
		t.Fatalf("problems %+v", problems)
	}
	for _, tl := range skills.StarlarkTools(loaded, connector{on: true}, r, nil) {
		if tl.Name == "briefing__tag" {
			return tl
		}
	}
	t.Fatal("no briefing__tag")
	return tools.InternalTool{}
}

func overview(t *testing.T, tl tools.InternalTool, person, tag string) (string, error) {
	t.Helper()
	args, _ := json.Marshal(map[string]string{"tag": tag})
	return tl.Run(context.Background(), tools.Invocation{Args: args, Person: person, Area: "kueche", DeviceID: "sat-kueche"})
}

// DO-06 briefing__tag reads the day in one call
func TestDO06_BriefingTagReadsTheDayInOneCall(t *testing.T) {
	var r dayReader
	out, err := overview(t, briefingTag(t, "Familie, Abfuhrtermine", &r), "anna", "2026-12-24")
	if err != nil {
		t.Fatal(err)
	}
	want := []string{
		`weather_forecast {"from":"2026-12-24","to":"2026-12-24"}`,
		`calendar_events {"calendar":"Familie","from":"2026-12-24","to":"2026-12-24"}`,
		`calendar_events {"calendar":"Abfuhrtermine","from":"2026-12-24","to":"2026-12-24"}`,
		`calendar_events {"calendar":"Anna","from":"2026-12-24","to":"2026-12-24"}`,
		`calendar_events {"calendar":"Pakete anna","from":"2026-12-24","to":"2026-12-24"}`,
		`todo_due {"list":"Anna","until":"2026-12-24"}`,
	}
	if strings.Join(r.calls, "\n") != strings.Join(want, "\n") {
		t.Errorf("calls\n%s\nwant\n%s", strings.Join(r.calls, "\n"), strings.Join(want, "\n"))
	}
	for _, tr := range r.turns {
		if tr != (startools.Turn{Person: "anna", Area: "kueche", DeviceID: "sat-kueche"}) {
			t.Errorf("turn %+v", tr)
		}
	}
	for _, part := range []string{"Tag 2026-12-24", "Wetter:\n<weather_forecast>", "Termine Familie:\n<calendar_events>",
		"Termine Anna:", "Termine Pakete anna:", "To-dos Anna:\n<todo_due>"} {
		if !strings.Contains(out, part) {
			t.Errorf("missing %q in\n%s", part, out)
		}
	}
	// The speaker's own calendar named in the setting is read once.
	r = dayReader{}
	overview(t, briefingTag(t, "anna, Pakete Anna", &r), "anna", "2026-12-24")
	if len(r.calls) != 4 {
		t.Errorf("own calendars twice: %v", r.calls)
	}
}

// DO-07 The day
func TestDO07_TheDay(t *testing.T) {
	var r dayReader
	tl := briefingTag(t, "", &r)
	dates := map[string]string{}
	for _, tag := range []string{"", "+0", "+1", "+2"} {
		r.calls = nil
		if _, err := overview(t, tl, "", tag); err != nil {
			t.Fatalf("%q: %v", tag, err)
		}
		var a struct{ From, To string }
		json.Unmarshal([]byte(strings.TrimPrefix(r.calls[0], "weather_forecast ")), &a)
		if a.From != a.To {
			t.Errorf("%q: from %s to %s", tag, a.From, a.To)
		}
		dates[tag] = a.From
	}
	parse := func(s string) time.Time { d, _ := time.Parse("2006-01-02", s); return d }
	if dates[""] != dates["+0"] || parse(dates["+1"]).Sub(parse(dates["+0"])) != 24*time.Hour ||
		parse(dates["+2"]).Sub(parse(dates["+0"])) != 48*time.Hour {
		t.Errorf("days %v", dates)
	}
	for _, word := range []string{"irgendwann", "morgen"} {
		if _, err := overview(t, tl, "", word); err == nil || !strings.Contains(err.Error(), word) {
			t.Errorf("%s: %v", word, err)
		}
	}
}

// DO-08 Nobody known
func TestDO08_NobodyKnown(t *testing.T) {
	var r dayReader
	if _, err := overview(t, briefingTag(t, "", &r), "", "2026-12-24"); err != nil {
		t.Fatal(err)
	}
	want := `weather_forecast {"from":"2026-12-24","to":"2026-12-24"}` + "\n" + `calendar_events {"from":"2026-12-24","to":"2026-12-24"}`
	if strings.Join(r.calls, "\n") != want || r.asked != 0 {
		t.Errorf("calls %v, speaker asked %d", r.calls, r.asked)
	}
	r = dayReader{}
	overview(t, briefingTag(t, "Familie", &r), "", "2026-12-24")
	if len(r.calls) != 2 || !strings.Contains(r.calls[1], `"calendar":"Familie"`) {
		t.Errorf("the setting only: %v", r.calls)
	}
}

// DO-09 Empty and failed sources
func TestDO09_FailedSources(t *testing.T) {
	r := dayReader{failing: map[string]bool{"weather_forecast": true}}
	out, err := overview(t, briefingTag(t, "Familie", &r), "anna", "2026-12-24")
	if err != nil || !strings.Contains(out, "Wetter: nicht lesbar: weather_forecast is down") || !strings.Contains(out, "Termine Familie:\n<calendar_events>") {
		t.Errorf("one fails: %q %v", out, err)
	}
	r = dayReader{failing: map[string]bool{"weather_forecast": true, "calendar_events": true, "todo_due": true}}
	if _, err := overview(t, briefingTag(t, "Familie", &r), "anna", "2026-12-24"); err == nil || !strings.Contains(err.Error(), "nichts lesbar") ||
		!strings.Contains(err.Error(), "weather_forecast is down") {
		t.Errorf("every read fails: %v", err)
	}
}

// DO-10 The model is told
func TestDO10_TheModelIsTold(t *testing.T) {
	var r dayReader
	tl := briefingTag(t, "", &r)
	if !strings.Contains(tl.Description, "nicht für eine einzelne Frage nach Terminen oder To-dos") ||
		!strings.Contains(tl.Description, "Fakten je Quelle") {
		t.Errorf("description %s", tl.Description)
	}
	md, err := os.ReadFile("../../skills/briefing/SKILL.md")
	if err != nil {
		t.Fatal(err)
	}
	for _, want := range []string{"Ruf `briefing__tag` mit dem Tag auf", "Lies diese Quellen nicht\n   noch einmal einzeln",
		"nimm\n   nicht `briefing__tag`, sondern `calendar_events`", "reads: [weather_forecast, calendar_events, todo_due]",
		"ruf briefing__tag mit tag +0 auf", "ruf briefing__tag mit tag +1 auf", "Lass weg, was es nicht gibt"} {
		if !strings.Contains(string(md), want) {
			t.Errorf("SKILL.md lacks %q", want)
		}
	}
}

// OK-08 The personal briefing gets every own calendar and list (the
// reading part: briefing__tag reads each of them)
func TestOK08_BriefingTagReadsEveryOwnCalendarAndList(t *testing.T) {
	r := dayReader{speaker: &startools.Speaker{Person: "Anna", Login: "anna", Calendar: "Anna privat", List: "Anna",
		Calendars: []string{"Anna privat", "Anna Arbeit", "Anna & Ben"}, Lists: []string{"Anna", "Anna Schule"}}}
	if _, err := overview(t, briefingTag(t, "Familie", &r), "anna", "2026-12-24"); err != nil {
		t.Fatal(err)
	}
	want := []string{
		`weather_forecast {"from":"2026-12-24","to":"2026-12-24"}`,
		`calendar_events {"calendar":"Familie","from":"2026-12-24","to":"2026-12-24"}`,
		`calendar_events {"calendar":"Anna privat","from":"2026-12-24","to":"2026-12-24"}`,
		`calendar_events {"calendar":"Anna Arbeit","from":"2026-12-24","to":"2026-12-24"}`,
		`calendar_events {"calendar":"Anna & Ben","from":"2026-12-24","to":"2026-12-24"}`,
		`todo_due {"list":"Anna","until":"2026-12-24"}`,
		`todo_due {"list":"Anna Schule","until":"2026-12-24"}`,
	}
	if strings.Join(r.calls, "\n") != strings.Join(want, "\n") {
		t.Errorf("calls\n%s\nwant\n%s", strings.Join(r.calls, "\n"), strings.Join(want, "\n"))
	}
}

// foreignReader is a dayReader whose foreign calendar is "Anna Arbeit", and
// whose calendar_events refuses that calendar as the calendar does.
type foreignReader struct{ dayReader }

func (r *foreignReader) Foreign(context.Context, string) []string { return []string{"Anna Arbeit"} }

func (r *foreignReader) ReadTool(ctx context.Context, name string, args json.RawMessage, turn startools.Turn) (string, bool, error) {
	if name == "calendar_events" && strings.Contains(string(args), "Anna Arbeit") {
		r.calls = append(r.calls, name+" "+string(args))
		return "Fehler: In den Kalender \"Anna Arbeit\" kann ich für diese Person nicht schauen", true, nil
	}
	return r.dayReader.ReadTool(ctx, name, args, turn)
}

// OK-17 A person's own calendar in the briefing's setting is left out for
// the house: its read is refused (which leaves the log line of the read)
// and the briefing says nothing of it.
func TestOK17_APersonsOwnCalendarInTheSettingIsLeftOutForTheHouse(t *testing.T) {
	r := &foreignReader{}
	loaded, problems := skills.Load([]string{"../../skills"}, map[string]map[string]any{"briefing": {"kalender": "Familie, Anna Arbeit"}})
	if len(problems) != 0 {
		t.Fatalf("problems %+v", problems)
	}
	var tl tools.InternalTool
	for _, x := range skills.StarlarkTools(loaded, connector{on: true}, r, nil) {
		if x.Name == "briefing__tag" {
			tl = x
		}
	}
	out, err := overview(t, tl, "", "2026-12-24")
	if err != nil {
		t.Fatal(err)
	}
	if strings.Contains(out, "Anna Arbeit") || !strings.Contains(out, "Termine Familie") {
		t.Errorf("overview:\n%s", out)
	}
	if !strings.Contains(strings.Join(r.calls, "\n"), `"calendar":"Anna Arbeit"`) {
		t.Errorf("the refused read is missing (no log line): %v", r.calls)
	}
}
