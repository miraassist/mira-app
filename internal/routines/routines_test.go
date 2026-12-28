package routines

import (
	"context"
	"fmt"
	"sort"
	"strings"
	"testing"
	"time"

	haws "github.com/miraassist/mira-app/internal/ha/ws"
	"github.com/miraassist/mira-app/internal/store"
)

// fakeSource is Home Assistant's logbook and recorder in memory: the
// changes of each entity, and the logbook entries.
type fakeSource struct {
	log      []LogEntry
	coverLog []Call // the covers' recorded action calls
	callErr  error
	asked    map[string]bool // the entities the logbook was asked for
	changes  map[string][]haws.Change
	calls    int
	failAt   map[time.Time]bool // a history call ending here fails
	// logSpans is what each logbook call spanned; one over logFail fails.
	logSpans []time.Duration
	logFail  time.Time
	// causedAt is when an entry's cause came: named only by a call that
	// reaches back to it, as Home Assistant does.
	causedAt map[time.Time]time.Time
}

func (f *fakeSource) Logbook(_ context.Context, ids []string, start, end time.Time) ([]LogEntry, error) {
	f.logSpans = append(f.logSpans, end.Sub(start))
	if !f.logFail.IsZero() && start.Before(f.logFail) && end.After(f.logFail) {
		return nil, fmt.Errorf("timed out")
	}
	want := map[string]bool{}
	for _, id := range ids {
		want[id] = true
	}
	f.asked = want
	var out []LogEntry
	for _, e := range f.log {
		if want[e.EntityID] && !e.At.Before(start) && !e.At.After(end) {
			if c, ok := f.causedAt[e.At]; ok && c.Before(start) {
				e.EventType = ""
			}
			out = append(out, e)
		}
	}
	return out, nil
}

func (f *fakeSource) CoverCalls(_ context.Context, start, end time.Time) ([]Call, error) {
	if f.callErr != nil {
		return nil, f.callErr
	}
	var out []Call
	for _, c := range f.coverLog {
		if !c.At.Before(start) && !c.At.After(end) {
			out = append(out, c)
		}
	}
	return out, nil
}

func (f *fakeSource) History(_ context.Context, ids []string, start, end time.Time) (map[string][]haws.Change, error) {
	f.calls++
	if f.failAt[end] {
		return nil, fmt.Errorf("history read failed")
	}
	out := map[string][]haws.Change{}
	for _, id := range ids {
		var at *haws.Change
		for _, c := range f.changes[id] {
			c := c
			if !c.At.After(start) {
				at = &c
				continue
			}
			if c.At.After(end) {
				break
			}
			if at != nil {
				out[id] = append(out[id], haws.Change{State: at.State, At: start})
				at = nil
			}
			out[id] = append(out[id], c)
		}
		if at != nil {
			out[id] = append(out[id], haws.Change{State: at.State, At: start})
		}
	}
	return out, nil
}

func (f *fakeSource) add(id, state string, at time.Time) {
	if f.changes == nil {
		f.changes = map[string][]haws.Change{}
	}
	f.changes[id] = append(f.changes[id], haws.Change{State: state, At: at})
	sort.Slice(f.changes[id], func(i, j int) bool { return f.changes[id][i].At.Before(f.changes[id][j].At) })
}

var berlin, _ = time.LoadLocation("Europe/Berlin")

// now is a fixed night: the tests do not read the clock.
var now = time.Date(2026, 12, 12, 3, 45, 0, 0, berlin)

func house() House {
	return House{
		Switched:   []string{"light.wohnzimmer", "light.flur", "cover.wohnzimmer", "light.kueche"},
		Names:      map[string]string{"light.wohnzimmer": "Wohnzimmerlicht", "light.flur": "Flurlicht"},
		Areas:      map[string]string{"light.wohnzimmer": "wohnzimmer", "light.flur": "flur", "cover.wohnzimmer": "wohnzimmer"},
		UserPerson: map[string]string{"u-stefan": "stefan"},
		Persons:    map[string]string{"stefan": "person.stefan"},
		Openings:   []string{"binary_sensor.haustuer"},
		Motion:     map[string][]string{"flur": {"binary_sensor.bewegung_flur"}},
		Workday:    "binary_sensor.workday",
		Location:   berlin,
	}
}

// daysAgo is a local time n days before now at hh:mm.
func daysAgo(n, hh, mm int) time.Time {
	d := now.AddDate(0, 0, -n)
	return time.Date(d.Year(), d.Month(), d.Day(), hh, mm, 0, 0, berlin)
}

// withSun gives the source sunsets at 16:30 and sunrises at 8:10 for the
// last days, the recorder reaching back that far.
func withSun(f *fakeSource, days int) {
	f.add(Sun, "below_horizon", daysAgo(days, 0, 0))
	for n := days; n >= 0; n-- {
		f.add(Sun, "above_horizon", daysAgo(n, 8, 10))
		f.add(Sun, "below_horizon", daysAgo(n, 16, 30))
	}
}

// RO-02 A switching by hand counts, one by an automation or by Mira on her
// own does not; one through Mira by voice counts once, as hers with its
// person.
func TestRO02_ASwitchingByHandCountsAnAutomationOrMiraOnHerOwnDoesNot(t *testing.T) {
	at := daysAgo(1, 22, 30)
	log := []LogEntry{
		{EntityID: "light.wohnzimmer", State: "off", At: at, UserID: "u-stefan", EventType: "call_service"},
		{EntityID: "light.wohnzimmer", State: "on", At: at.Add(time.Minute)},
		{EntityID: "light.wohnzimmer", State: "off", At: at.Add(2 * time.Minute), UserID: "u-stefan", EventType: "automation_triggered"},
		{EntityID: "light.wohnzimmer", State: "on", At: at.Add(3*time.Minute + 2*time.Second), UserID: "u-stefan", EventType: "call_service"},
		{EntityID: "light.wohnzimmer", State: "off", At: at.Add(4*time.Minute + time.Second), UserID: "u-stefan", EventType: "call_service"},
	}
	own := []store.UserAction{
		{At: at.Add(3 * time.Minute), EntityID: "light.wohnzimmer", Action: "on", Person: "anna", Channel: "voice"},
		{At: at.Add(4 * time.Minute), EntityID: "light.wohnzimmer", Action: "off", Channel: "background"},
	}
	read := userActions(log, nil, own, house())
	got, automated := read.actions, read.automated
	want := []string{"off stefan false", "on - false", "on anna true"}
	var have []string
	for _, a := range got {
		p := a.Person
		if p == "" {
			p = "-"
		}
		have = append(have, fmt.Sprintf("%s %s %v", a.Action, p, a.Voice))
	}
	if strings.Join(have, "|") != strings.Join(want, "|") {
		t.Errorf("user actions %v, want %v", have, want)
	}
	if len(automated["light.wohnzimmer\x00off"]) != 1 {
		t.Errorf("automated %v", automated)
	}
}

// RO-04 A candidate's dossier says what its scenes share: 6 evenings between
// 22:20 and 22:45, all on workdays with Stefan home.
func TestRO04_ACandidatesDossierSaysWhatItsScenesShare(t *testing.T) {
	f := &fakeSource{}
	withSun(f, 30)
	f.add("person.stefan", "home", daysAgo(30, 0, 0))
	f.add("binary_sensor.workday", "on", daysAgo(30, 0, 0))
	for i, mm := range []int{20, 25, 30, 35, 40, 45} {
		f.log = append(f.log, LogEntry{EntityID: "light.wohnzimmer", State: "off", At: daysAgo(i+1, 22, mm),
			UserID: "u-stefan", EventType: "call_service"})
	}
	res, err := Search(context.Background(), f, house(), nil, now, nil)
	if err != nil {
		t.Fatal(err)
	}
	if len(res.Dossiers) != 1 {
		t.Fatalf("dossiers %+v", res.Dossiers)
	}
	d := res.Dossiers[0]
	if d.Entity != "light.wohnzimmer" || d.Action != "off" || d.Days != 6 || len(d.Scenes) != 6 ||
		d.Time.Median != "22:35" || d.Time.Minutes != 10 || d.Persons["stefan"] != 6 {
		t.Errorf("dossier %+v", d)
	}
	if strings.Join(d.Always, ",") != "stefan home,sun below horizon,workday" {
		t.Errorf("always %v", d.Always)
	}
}

// RO-05 A dossier shows the sun's offset and what came before: shutters an
// hour after sunset at clock times far apart; the hall light just after the
// front door, which at other times rarely opens.
func TestRO05_ADossierShowsTheSunsOffsetAndWhatCameBefore(t *testing.T) {
	f := &fakeSource{}
	// Sunsets moving by 10 minutes a day.
	f.add(Sun, "below_horizon", daysAgo(30, 0, 0))
	for n := 30; n >= 0; n-- {
		f.add(Sun, "above_horizon", daysAgo(n, 8, 0))
		f.add(Sun, "below_horizon", daysAgo(n, 16, 0).Add(time.Duration(n*10)*time.Minute))
	}
	f.add("binary_sensor.haustuer", "off", daysAgo(30, 0, 0))
	for n := 1; n <= 7; n++ {
		sunset := daysAgo(n, 16, 0).Add(time.Duration(n*10) * time.Minute)
		f.log = append(f.log, LogEntry{EntityID: "cover.wohnzimmer", State: "closed", At: sunset.Add(time.Hour + time.Duration(n)*time.Minute)})
	}
	for n := 1; n <= 9; n++ {
		door := daysAgo(n, 18, 2*n)
		f.add("binary_sensor.haustuer", "on", door)
		f.add("binary_sensor.haustuer", "off", door.Add(time.Minute))
		if n != 9 {
			f.log = append(f.log, LogEntry{EntityID: "light.flur", State: "on", At: door.Add(2 * time.Minute), UserID: "u-stefan", EventType: "call_service"})
		}
	}
	res, err := Search(context.Background(), f, house(), nil, now, nil)
	if err != nil {
		t.Fatal(err)
	}
	by := map[string]Dossier{}
	for _, d := range res.Dossiers {
		by[d.Entity] = d
	}
	c := by["cover.wohnzimmer"]
	if c.Sunset == nil || c.Sunset.Median != "+64" || c.Sunset.Minutes > 3 || c.Time.Minutes < 20 {
		t.Errorf("shutters: sunset %+v, time %+v", c.Sunset, c.Time)
	}
	h := by["light.flur"]
	var door *Event
	for i := range h.Before {
		if h.Before[i].Event == "binary_sensor.haustuer → on" {
			door = &h.Before[i]
		}
	}
	if door == nil || door.Scenes != 8 || door.Controls > 1 {
		t.Errorf("hall light before %+v (controls %d)", h.Before, h.Controls)
	}
}

// RO-06 What an automation does too, what is excluded or too rare is no
// candidate; what was declined still is, and its dossier names the no
// (decision 8: the no holds for the routine, the model sees it).
func TestRO06_WhatIsAutomatedExcludedOrRareIsNoCandidate(t *testing.T) {
	f := &fakeSource{}
	withSun(f, 30)
	for n := 1; n <= 6; n++ {
		f.log = append(f.log,
			LogEntry{EntityID: "light.wohnzimmer", State: "off", At: daysAgo(n, 22, 30)}, // declined at a time
			LogEntry{EntityID: "light.kueche", State: "on", At: daysAgo(n, 7, 0)},        // an automation does it too
			LogEntry{EntityID: "light.kueche", State: "on", At: daysAgo(n, 7, 1), EventType: "automation_triggered"},
			LogEntry{EntityID: "light.garten", State: "on", At: daysAgo(n, 20, 0)}, // not in Switched (labelled)
		)
	}
	for n := 1; n <= 4; n++ {
		f.log = append(f.log, LogEntry{EntityID: "light.flur", State: "on", At: daysAgo(n, 19, 0)}) // 4 days only
	}
	res, err := Search(context.Background(), f, house(), nil, now, func(entity, action string) []string {
		if entity == "light.wohnzimmer" && action == "off" {
			return []string{"no: time"}
		}
		return nil
	})
	if err != nil {
		t.Fatal(err)
	}
	if len(res.Dossiers) != 1 || res.Dossiers[0].Entity != "light.wohnzimmer" ||
		strings.Join(res.Dossiers[0].Answered, ",") != "no: time" {
		t.Errorf("dossiers %+v", res.Dossiers)
	}
}

// RO-13 (the search): with 10 days of history the dossiers use the 10 days.
func TestRO13_TheDossiersUseTheDaysThereAre(t *testing.T) {
	f := &fakeSource{}
	withSun(f, 10)
	for n := 1; n <= 6; n++ {
		f.log = append(f.log, LogEntry{EntityID: "light.wohnzimmer", State: "off", At: daysAgo(n, 22, 30)})
	}
	res, err := Search(context.Background(), f, house(), nil, now, nil)
	if err != nil {
		t.Fatal(err)
	}
	if res.NoSun || len(res.Dossiers) != 1 || res.Dossiers[0].Days != 6 {
		t.Errorf("no sun %v dossiers %+v", res.NoSun, res.Dossiers)
	}
}

// RO-33 (the search): a house that does not record the sun gets its dossier,
// with scenes that name no sun.
func TestRO33_WithoutTheSunTheScenesNameNone(t *testing.T) {
	f := &fakeSource{}
	for n := 1; n <= 7; n++ {
		f.log = append(f.log, LogEntry{EntityID: "light.wohnzimmer", State: "off", At: daysAgo(n, 22, 30)})
	}
	res, err := Search(context.Background(), f, house(), nil, now, nil)
	if err != nil {
		t.Fatal(err)
	}
	if !res.NoSun || len(res.Dossiers) != 1 || len(res.Dossiers[0].Scenes) != 7 {
		t.Fatalf("no sun %v dossiers %+v", res.NoSun, res.Dossiers)
	}
	for _, s := range res.Dossiers[0].Scenes {
		if s.Sun != "" || s.Sunset != nil || s.Sunrise != nil {
			t.Errorf("a scene names the sun: %+v", s)
		}
	}
	if !strings.Contains(res.Describe(), "no_sun=true") {
		t.Errorf("log %q", res.Describe())
	}
}

// RO-14 At most 20 dossiers a night: those with the most days, the rest
// wait; a scene whose history cannot be read is left out and named.
func TestRO14_AtMost20DossiersANight(t *testing.T) {
	f := &fakeSource{failAt: map[time.Time]bool{}}
	withSun(f, 30)
	h := house()
	h.Switched = nil
	for i := 0; i < 25; i++ {
		id := fmt.Sprintf("light.l%02d", i)
		h.Switched = append(h.Switched, id)
		for n := 1; n <= 5+i%10; n++ {
			f.log = append(f.log, LogEntry{EntityID: id, State: "on", At: daysAgo(n, 6, i)})
		}
	}
	f.failAt[daysAgo(1, 6, 9)] = true // light.l09 has 14 days: among the 20
	res, err := Search(context.Background(), f, h, nil, now, nil)
	if err != nil {
		t.Fatal(err)
	}
	if len(res.Dossiers) != 20 || res.Waiting != 5 {
		t.Fatalf("dossiers %d waiting %d", len(res.Dossiers), res.Waiting)
	}
	for _, d := range res.Dossiers {
		if d.Days < 6 { // 25 candidates with 5 to 14 days: the 20th has 6
			t.Errorf("a dossier with %d days among the 20", d.Days)
		}
	}
	if len(res.Skipped) != 1 || !strings.Contains(res.Skipped[0], "light.l09") {
		t.Errorf("skipped %v", res.Skipped)
	}
}

// RO-23 The logbook is read day by day: no call over more than a day and
// its lead, every entry once (one on the border too), a cause just before
// the border still named; a day that cannot be read ends the search.
func TestRO23_TheLogbookIsReadDayByDay(t *testing.T) {
	f := &fakeSource{causedAt: map[time.Time]time.Time{}}
	withSun(f, 30)
	for n := 1; n <= 6; n++ {
		border := now.Add(-time.Duration(n) * 24 * time.Hour)
		at := border.Add(time.Second)
		f.causedAt[at] = border.Add(-time.Second)
		f.log = append(f.log,
			LogEntry{EntityID: "light.kueche", State: "on", At: at, EventType: "automation_triggered"},
			LogEntry{EntityID: "light.wohnzimmer", State: "off", At: border, UserID: "u-stefan", EventType: "call_service"},
			LogEntry{EntityID: "light.wohnzimmer", State: "on", At: border.Add(-30 * time.Minute), UserID: "u-stefan", EventType: "call_service"})
	}
	res, err := Search(context.Background(), f, house(), nil, now, nil)
	if err != nil {
		t.Fatal(err)
	}
	if len(f.logSpans) != 42 {
		t.Errorf("%d logbook calls, want one per day of the window", len(f.logSpans))
	}
	for _, s := range f.logSpans {
		if s > 25*time.Hour {
			t.Errorf("a logbook call over %v", s)
		}
	}
	if len(res.Dossiers) != 2 {
		t.Fatalf("dossiers %+v, want the living room light's off and on", res.Dossiers)
	}
	for _, d := range res.Dossiers {
		if d.Entity != "light.wohnzimmer" || len(d.Scenes) != 6 {
			t.Errorf("%s %s has %d scenes, want 6 of the living room light", d.Entity, d.Action, len(d.Scenes))
		}
	}

	f.logFail = daysAgo(3, 12, 0)
	_, err = Search(context.Background(), f, house(), nil, now, nil)
	if err == nil || !strings.Contains(err.Error(), f.logFail.Format("2006-01-02")) || !strings.Contains(err.Error(), "timed out") {
		t.Errorf("error %v, want the unreadable day named", err)
	}
}
