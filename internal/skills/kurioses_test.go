package skills_test

import (
	"context"
	"encoding/json"
	"fmt"
	"net/url"
	"strings"
	"testing"
	"time"

	"github.com/miraassist/mira-app/internal/skills"
	"github.com/miraassist/mira-app/internal/startools"
)

// The shipped skill kurioses (docs/spec/kurioses.md).

// wikiFake answers the archive pages of "Schon gewusst?": by default two
// boxes a day, each saying its year, month, day and place; pages[...]
// replaces a page's wikitext, status answers every request with it.
type wikiFake struct {
	pages  map[string]string
	status int
	asked  []string
}

var monate = []string{"", "Januar", "Februar", "März", "April", "Mai", "Juni", "Juli", "August", "September",
	"Oktober", "November", "Dezember"}

func (f *wikiFake) Request(_ context.Context, _, _, raw string, _ []byte) (int, []byte, error) {
	u, _ := url.Parse(raw)
	page := u.Query().Get("page")
	f.asked = append(f.asked, page)
	if f.status != 0 {
		return f.status, []byte("You are making too many requests to the API."), nil
	}
	text, ok := f.pages[page]
	if !ok {
		var y, m int
		if _, err := fmt.Sscanf(page, "Wikipedia:Hauptseite/Schon_gewusst/Archiv/%d/%d", &y, &m); err != nil {
			return 404, []byte("{}"), nil //nolint:nilerr // a page that is no archive page is not found, as the real wiki answers
		}
		text = archiveMonth(y, m)
	}
	body, _ := json.Marshal(map[string]any{"parse": map[string]any{"title": page, "wikitext": text}})
	return 200, body, nil
}

// archiveMonth is a month of the archive with two boxes a day, newest
// first, in the two forms the archive uses.
func archiveMonth(y, m int) string {
	days := time.Date(y, time.Month(m)+1, 0, 0, 0, 0, 0, time.UTC).Day()
	var b strings.Builder
	b.WriteString("{{Navigationsleiste Hauptseite Schon-gewusst-Archiv|" + fmt.Sprint(y) + "}}\n\n")
	for d := days; d >= 1; d-- {
		fmt.Fprintf(&b, "{{Hauptseite Schon-gewusst-Archivbox\n|Datum=%d. %s %d\n|Text=Fakt [[Artikel %d-%d-%d-a]] eins.\n|Bild=[[Datei:X.jpg|{{Bildgröße|SG|1|2}}|rechts]]\n}}\n\n",
			d, monate[m], y, y, m, d)
		fmt.Fprintf(&b, "{{Hauptseite Schon-gewusst-Archivbox|Datum = %d. %s %d\n|Text = Fakt [[Artikel %d-%d-%d-b|zwei]].\n}}\n\n",
			d, monate[m], y, y, m, d)
	}
	return b.String()
}

func runFakt(t *testing.T, f *wikiFake, now time.Time, args map[string]any) (map[string]any, error) {
	t.Helper()
	loaded, problems := skills.Load([]string{"../../skills"}, map[string]map[string]any{"kurioses": {}})
	if len(problems) > 0 || len(loaded) != 1 {
		t.Fatalf("kurioses did not load: %v", problems)
	}
	raw, _ := json.Marshal(args)
	res := loaded[0].Starlark.Call(context.Background(), "fakt", raw, startools.Env{Requester: f, Now: func() time.Time { return now }})
	if res.Err != nil {
		return nil, res.Err
	}
	var out map[string]any
	if err := json.Unmarshal([]byte(res.Text), &out); err != nil {
		t.Fatalf("fakt: %q", res.Text)
	}
	return out, nil
}

func day(y, m, d int) time.Time { return time.Date(y, time.Month(m), d, 9, 0, 0, 0, time.UTC) }

// KU-01 The fact of the day comes from the same day of the source year
func TestKU01_TheFactOfTheDayComesFromTheSameDayOfTheSourceYear(t *testing.T) {
	f := &wikiFake{}
	// Given the date 2026-11-29; when the tool is asked for nummer 1
	out, err := runFakt(t, f, day(2026, 11, 29), map[string]any{})
	if err != nil {
		t.Fatal(err)
	}
	// Then it reads the archive of November 2025 only
	if len(f.asked) != 1 || f.asked[0] != "Wikipedia:Hauptseite/Schon_gewusst/Archiv/2025/11" {
		t.Errorf("asked %v", f.asked)
	}
	// And gives the first entry dated 29 November 2025
	if out["fakt"] != "Fakt Artikel 2025-11-29-a eins." || out["archiv"] != "29. November 2025" || out["nummer"] != 1.0 {
		t.Errorf("fakt %v", out)
	}
}

// KU-02 Every calendar year reads another archive year
func TestKU02_EveryCalendarYearReadsAnotherArchiveYear(t *testing.T) {
	for year, want := range map[int]string{2026: "2025", 2027: "2024", 2042: "2009", 2043: "2025"} {
		f := &wikiFake{}
		if _, err := runFakt(t, f, day(year, 3, 1), map[string]any{}); err != nil {
			t.Fatal(err)
		}
		if len(f.asked) != 1 || f.asked[0] != "Wikipedia:Hauptseite/Schon_gewusst/Archiv/"+want+"/03" {
			t.Errorf("%d asked %v", year, f.asked)
		}
	}
}

// KU-03 No fact repeats within a year
func TestKU03_NoFactRepeatsWithinAYear(t *testing.T) {
	// Given a fake archive with two entries a day for 2009 to 2025
	f := &wikiFake{}
	seen := map[string]string{}
	// When the tool is asked for nummer 1 on every day of 2027
	for d := day(2027, 1, 1); d.Year() == 2027; d = d.AddDate(0, 0, 1) {
		out, err := runFakt(t, f, d, map[string]any{"nummer": 1})
		if err != nil {
			t.Fatal(err)
		}
		// Then no two days give the same entry
		fakt, _ := out["fakt"].(string)
		if was, ok := seen[fakt]; ok {
			t.Fatalf("%s repeats %s: %s", d.Format("2006-01-02"), was, fakt)
		}
		seen[fakt] = d.Format("2006-01-02")
	}
	if len(seen) != 365 {
		t.Errorf("%d facts", len(seen))
	}
}

// KU-04 More facts of a day come from the years before
func TestKU04_MoreFactsOfADayComeFromTheYearsBefore(t *testing.T) {
	// Given the source day has two entries
	f := &wikiFake{}
	two, err := runFakt(t, f, day(2027, 5, 4), map[string]any{"nummer": 2})
	if err != nil {
		t.Fatal(err)
	}
	if two["fakt"] != "Fakt zwei." || len(f.asked) != 1 {
		t.Errorf("nummer 2: %v, asked %v", two, f.asked)
	}
	// When the tool is asked for nummer 3
	f = &wikiFake{}
	out, err := runFakt(t, f, day(2027, 5, 4), map[string]any{"nummer": 3})
	if err != nil {
		t.Fatal(err)
	}
	// Then it gives the first entry of the same day one source year later
	// (2027 reads 2024; the year after is 2025, which 2026 read).
	if out["fakt"] != "Fakt Artikel 2025-5-4-a eins." || len(f.asked) != 2 ||
		f.asked[1] != "Wikipedia:Hauptseite/Schon_gewusst/Archiv/2025/05" {
		t.Errorf("nummer 3: %v, asked %v", out, f.asked)
	}
	// 2025 wraps to 2009: 2026's nummer 3 is 2009's.
	f = &wikiFake{}
	if out, err = runFakt(t, f, day(2026, 5, 4), map[string]any{"nummer": 3}); err != nil ||
		out["fakt"] != "Fakt Artikel 2009-5-4-a eins." {
		t.Errorf("wrap: %v %v", out, err)
	}
}

// KU-05 A day without entries passes on to the next year
func TestKU05_ADayWithoutEntriesPassesOnToTheNextYear(t *testing.T) {
	// Given the date 2028-02-29 and a source year without 29 February
	// (2028 reads 2023, whose February has 28 days)
	f := &wikiFake{}
	// When the tool is asked for nummer 1
	out, err := runFakt(t, f, day(2028, 2, 29), map[string]any{})
	if err != nil {
		t.Fatal(err)
	}
	// Then it gives the first entry of 29 February of the next year in the list
	if out["fakt"] != "Fakt Artikel 2024-2-29-a eins." || len(f.asked) != 2 {
		t.Errorf("fakt %v, asked %v", out, f.asked)
	}
}

// KU-06 The wikitext is cleaned to plain text
func TestKU06_TheWikitextIsCleanedToPlainText(t *testing.T) {
	// Given an entry with a piped link, a plain link, italics, soft hyphens,
	// a non-breaking space and a template
	page := "{{Hauptseite Schon-gewusst-Archivbox\n|Datum=29. November 2025\n" +
		"|Text=Die ''[[Quittung vom Salisberg|Quittung]]'' aus der [[Schweiz]] datiert auf den 5.&nbsp;April&nbsp;130 " +
		"und zeigt Unter&shy;grund&shy;armee e-&#65279;Moll {{lang|la|Salisbergum}}<ref>Beleg</ref>{{Anker|x}}.\n" +
		"|Bild=[[Datei:Q.jpg|{{Bildgröße|SG|1|2}}|rechts]]\n}}\n"
	f := &wikiFake{pages: map[string]string{"Wikipedia:Hauptseite/Schon_gewusst/Archiv/2025/11": page}}
	out, err := runFakt(t, f, day(2026, 11, 29), map[string]any{})
	if err != nil {
		t.Fatal(err)
	}
	// Then the tool's fakt has the links' shown text, no markup, no template
	// and single spaces
	if want := "Die Quittung aus der Schweiz datiert auf den 5. April 130 und zeigt Untergrundarmee e-Moll Salisbergum."; out["fakt"] != want {
		t.Errorf("fakt\n got %q\nwant %q", out["fakt"], want)
	}
	// And artikel names the linked articles and quelle the first one's address
	art, _ := out["artikel"].([]any)
	if len(art) != 2 || art[0] != "Quittung vom Salisberg" || art[1] != "Schweiz" ||
		out["quelle"] != "https://de.wikipedia.org/wiki/Quittung_vom_Salisberg" {
		t.Errorf("artikel %v, quelle %v", out["artikel"], out["quelle"])
	}
}

// KU-07 A broken box is left out with a trace
func TestKU07_ABrokenBoxIsLeftOutWithATrace(t *testing.T) {
	// Given a box without Text beside good boxes of the same day
	page := "{{Hauptseite Schon-gewusst-Archivbox\n|Datum=29. November 2025\n|Bild=\n}}\n" +
		"{{Hauptseite Schon-gewusst-Archivbox\n|Text=Ohne Datum.\n}}\n" +
		"{{Hauptseite Schon-gewusst-Archivbox\n|Datum=29. November 2025\n|Text=Gut.\n}}\n"
	f := &wikiFake{pages: map[string]string{"Wikipedia:Hauptseite/Schon_gewusst/Archiv/2025/11": page}}
	loaded, _ := skills.Load([]string{"../../skills"}, map[string]map[string]any{"kurioses": {}})
	now := day(2026, 11, 29)
	res := loaded[0].Starlark.Call(context.Background(), "fakt", []byte(`{}`), startools.Env{Requester: f, Now: func() time.Time { return now }})
	// Then the tool gives a good entry
	if res.Err != nil || !strings.Contains(res.Text, `"fakt":"Gut."`) {
		t.Fatalf("text %q, err %v", res.Text, res.Err)
	}
	// And the log has a line with the broken box's start
	var prints []string
	for _, e := range res.Events {
		if e.Kind == "print" {
			prints = append(prints, e.Message)
		}
	}
	if len(prints) != 2 || !strings.Contains(prints[0], "no text") || !strings.Contains(prints[1], "no date: |Text=Ohne Datum.") {
		t.Errorf("prints %q", prints)
	}
}

// KU-08 Wikipedia refusing is the tool's error, without a retry
func TestKU08_WikipediaRefusingIsTheToolsErrorWithoutARetry(t *testing.T) {
	// Given the fake archive answers 429
	f := &wikiFake{status: 429}
	_, err := runFakt(t, f, day(2026, 11, 29), map[string]any{})
	// Then the tool's error names the status and the address
	if err == nil || !strings.Contains(err.Error(), "Status 429") ||
		!strings.Contains(err.Error(), "Archiv/2025/11") || !strings.Contains(err.Error(), "too many requests") {
		t.Errorf("error %v", err)
	}
	// And exactly one request was sent
	if len(f.asked) != 1 {
		t.Errorf("asked %v", f.asked)
	}
}

// KU-09 Wrong arguments name themselves
func TestKU09_WrongArgumentsNameThemselves(t *testing.T) {
	f := &wikiFake{}
	if _, err := runFakt(t, f, day(2026, 11, 29), map[string]any{"nummer": 7}); err == nil ||
		!strings.Contains(err.Error(), "nummer must be between 1 and 6.") {
		t.Errorf("nummer 7: %v", err)
	}
	if _, err := runFakt(t, f, day(2026, 11, 29), map[string]any{"datum": "gestern"}); err == nil ||
		!strings.Contains(err.Error(), "„gestern“") {
		t.Errorf("datum: %v", err)
	}
	if len(f.asked) != 0 {
		t.Errorf("asked %v", f.asked)
	}
	// A datum that is right reads that day.
	out, err := runFakt(t, f, day(2026, 11, 29), map[string]any{"datum": "2026-11-28"})
	if err != nil || out["fakt"] != "Fakt Artikel 2025-11-28-a eins." {
		t.Errorf("datum 2026-11-28: %v %v", out, err)
	}
}

// KU-10 The job template makes no first job
func TestKU10_TheJobTemplateMakesNoFirstJob(t *testing.T) {
	loaded, problems := skills.Load([]string{"../../skills"}, map[string]map[string]any{"kurioses": {}})
	if len(problems) > 0 || len(loaded) != 1 {
		t.Fatalf("kurioses did not load: %v", problems)
	}
	// When the skill is switched on, then no scheduled job of kurioses is written
	if first := skills.FirstJobs(loaded[0].Templates); len(first) != 0 || len(loaded[0].Schedules) != 0 {
		t.Errorf("first jobs %v, schedules %v", first, loaded[0].Schedules)
	}
	// And the template taeglich is offered on the skill's entry
	if _, ok := loaded[0].Template("taeglich"); !ok {
		t.Errorf("templates %v", loaded[0].Templates)
	}
}

// KU-13 The morning briefing uses the fact of the day
func TestKU13_TheMorningBriefingUsesTheFactOfTheDay(t *testing.T) {
	loaded, problems := skills.Load([]string{"../../skills"}, map[string]map[string]any{"briefing": {}})
	if len(problems) > 0 || len(loaded) != 1 {
		t.Fatalf("briefing did not load: %v", problems)
	}
	// Given kurioses is switched on, when the job morgen runs: its run gets
	// kurioses (KU-11, KU-12) and its task says to end with the fact
	for _, sc := range loaded[0].Schedules {
		if sc.Name != "morgen" {
			if len(sc.Uses) != 0 {
				t.Errorf("%s uses %v", sc.Name, sc.Uses)
			}
			continue
		}
		if len(sc.Uses) != 1 || sc.Uses[0] != "kurioses" ||
			!strings.Contains(sc.Task, "kurioses__fakt hast, den Fakt des Tages: ruf es mit nummer 1 auf") {
			t.Errorf("morgen: uses %v, task %q", sc.Uses, sc.Task)
		}
		return
	}
	t.Error("no job morgen")
}
