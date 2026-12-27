package routines

import (
	"context"
	"errors"
	"fmt"
	"strings"
	"testing"
	"time"

	"github.com/miraassist/mira-app/internal/store"
)

const shutter = "cover.wohnzimmer"

// move is a movement as Home Assistant's logbook has it: its start with the
// cause, its end 14 seconds later without one (state table, rows 7 and 8).
func move(at time.Time, start, end, user, event string) []LogEntry {
	return []LogEntry{
		{EntityID: shutter, State: start, At: at, UserID: user, EventType: event},
		{EntityID: shutter, State: end, At: at.Add(14 * time.Second)},
	}
}

func pos(p float64) *float64 { return &p }

// described are the user actions in short: "closed stefan voice".
func described(list []Action) string {
	var out []string
	for _, a := range list {
		s := a.Action
		if a.Person != "" {
			s += " " + a.Person
		}
		if a.Voice {
			s += " voice"
		}
		out = append(out, s)
	}
	return strings.Join(out, ", ")
}

func search(t *testing.T, f *fakeSource) Result {
	t.Helper()
	withSun(f, 30)
	res, err := Search(context.Background(), f, house(), nil, now, nil)
	if err != nil {
		t.Fatal(err)
	}
	return res
}

// RO-18 A cover an automation moves is no candidate, neither with "open"
// nor with "opening" (issue 19).
func TestRO18_ACoverAnAutomationMovesIsNoCandidate(t *testing.T) {
	f := &fakeSource{}
	for n := 1; n <= 7; n++ {
		f.log = append(f.log, move(daysAgo(n, 8, 36), "opening", "open", "", "automation_triggered")...)
	}
	if res := search(t, f); len(res.Dossiers) != 0 || res.Dropped != 0 {
		t.Errorf("dossiers %+v, dropped %d", res.Dossiers, res.Dropped)
	}
}

// RO-19 A cover a person moves is one user action with its person, at the
// time of its start.
func TestRO19_ACoverAPersonMovesIsOneUserActionAtItsStart(t *testing.T) {
	f := &fakeSource{}
	for n := 1; n <= 7; n++ {
		start := daysAgo(n, 17, 0).Add(50 * time.Second) // it ends in the next minute
		f.log = append(f.log, move(start, "closing", "closed", "u-stefan", "call_service")...)
	}
	res := search(t, f)
	if len(res.Dossiers) != 1 {
		t.Fatalf("dossiers %+v", res.Dossiers)
	}
	if d := res.Dossiers[0]; d.Action != "closed" || d.Persons["stefan"] != 7 || len(d.Scenes) != 7 || d.Time.Median != "17:00" {
		t.Errorf("dossier %+v", d)
	}
}

// RO-20 A cover Mira moves counts as hers: by voice once, with its person;
// in the background not at all. Both as the logbook alone has it and with
// the recorded calls, which come before her note.
func TestRO20_ACoverMiraMovesCountsAsHers(t *testing.T) {
	voice, job := daysAgo(1, 20, 0), daysAgo(1, 21, 0)
	log := append(move(voice, "closing", "closed", "u-stefan", "call_service"),
		move(job, "opening", "open", "u-stefan", "call_service")...)
	own := []store.UserAction{
		{At: voice, EntityID: shutter, Action: "position 0", Person: "anna", Channel: "voice"},
		{At: job, EntityID: shutter, Action: "position 100", Channel: "background"},
	}
	calls := []Call{
		{At: voice.Add(-2 * time.Second), Service: "set_cover_position", Position: pos(0), EntityIDs: []string{shutter}, UserID: "u-stefan"},
		{At: job.Add(-2 * time.Second), Service: "open_cover", EntityIDs: []string{shutter}, UserID: "u-stefan"},
	}
	for name, c := range map[string][]Call{"logbook alone": nil, "with the calls": calls} {
		if got := described(userActions(log, c, own, house()).actions); got != "closed anna voice" {
			t.Errorf("%s: %q", name, got)
		}
	}
}

// RO-21 A movement stopped halfway counts as nothing, of a reversed one the
// second counts, an automation's stopped by a person stays the automation's;
// with the logbook alone and with the calls.
func TestRO21_AMovementStoppedHalfwayOrReversed(t *testing.T) {
	at := daysAgo(1, 12, 0)
	s := func(n int) time.Time { return at.Add(time.Duration(n) * time.Second) }
	entry := func(n int, state, user, event string) LogEntry {
		return LogEntry{EntityID: shutter, State: state, At: s(n), UserID: user, EventType: event}
	}
	call := func(n int, service, user, event string) Call {
		return Call{At: s(n), Service: service, EntityIDs: []string{shutter}, UserID: user, EventType: event}
	}
	for _, tc := range []struct {
		name      string
		log       []LogEntry
		calls     []Call
		want      string
		automated int
	}{
		{"stopped halfway",
			[]LogEntry{entry(0, "closing", "u-stefan", "call_service"), entry(7, "open", "u-stefan", "call_service")},
			[]Call{call(0, "close_cover", "u-stefan", ""), call(7, "stop_cover", "u-stefan", "")}, "", 0},
		{"stopped at the cover itself",
			[]LogEntry{entry(0, "closing", "u-stefan", "call_service"), entry(7, "open", "", "")},
			[]Call{call(0, "close_cover", "u-stefan", "")}, "", 0},
		{"reversed",
			[]LogEntry{entry(0, "closing", "u-stefan", "call_service"), entry(2, "opening", "u-stefan", "call_service"), entry(16, "open", "", "")},
			[]Call{call(0, "close_cover", "u-stefan", ""), call(2, "open_cover", "u-stefan", "")}, "open stefan", 0},
		{"an automation's stopped",
			[]LogEntry{entry(0, "opening", "", "automation_triggered"), entry(2, "open", "u-stefan", "call_service")},
			[]Call{call(0, "open_cover", "", "automation_triggered"), call(2, "stop_cover", "u-stefan", "")}, "", 1},
	} {
		for _, calls := range [][]Call{nil, tc.calls} {
			read := userActions(tc.log, calls, nil, house())
			if got := described(read.actions); got != tc.want || len(read.automated[shutter+"\x00open"]) != tc.automated {
				t.Errorf("%s (%d calls): %q, automated %v", tc.name, len(calls), got, read.automated)
			}
		}
	}
}

// RO-22 A cover without a movement before its end counts as by hand, as a
// wall switch; `unavailable` in the middle of a movement changes nothing.
func TestRO22_ACoverWithoutAMovementCountsAsByHand(t *testing.T) {
	f := &fakeSource{}
	for n := 1; n <= 7; n++ {
		f.log = append(f.log, LogEntry{EntityID: shutter, State: "closed", At: daysAgo(n, 18, 0)})
	}
	if res := search(t, f); len(res.Dossiers) != 1 || res.Dossiers[0].Action != "closed" || res.Dossiers[0].Persons["-"] != 7 {
		t.Errorf("dossiers %+v", res.Dossiers)
	}
	at := daysAgo(1, 8, 0)
	log := move(at, "opening", "open", "", "automation_triggered")
	log = append(log, LogEntry{EntityID: shutter, State: "unavailable", At: at.Add(3 * time.Second)})
	read := userActions(log, nil, nil, house())
	if len(read.actions) != 0 || len(read.automated[shutter+"\x00open"]) != 1 {
		t.Errorf("unavailable in between: %+v", read)
	}
}

// RO-25 A person's move between two positions is a user action, whether the
// cover's state stays "open" (no logbook entry) or it reports the movement,
// which is not counted again; its task sets the position.
func TestRO25_APersonsMoveBetweenTwoPositionsIsAUserAction(t *testing.T) {
	for _, reports := range []bool{false, true} {
		f := &fakeSource{}
		for n := 1; n <= 7; n++ {
			at := daysAgo(n, 19, 0)
			f.coverLog = append(f.coverLog, Call{At: at, Service: "set_cover_position", Position: pos(21), EntityIDs: []string{shutter}, UserID: "u-stefan"})
			if reports {
				f.log = append(f.log, move(at.Add(time.Second), "closing", "open", "u-stefan", "call_service")...)
			}
		}
		res := search(t, f)
		if len(res.Dossiers) != 1 || res.Dropped != 0 {
			t.Fatalf("reports %v: dropped %d, dossiers %+v", reports, res.Dropped, res.Dossiers)
		}
		d := res.Dossiers[0]
		if d.Action != "position 20" || d.Persons["stefan"] != 7 || len(d.Scenes) != 7 {
			t.Errorf("reports %v: dossier %+v", reports, d)
		}
		if sw, err := Switching(d.Entity, d.Action); err != nil || fmt.Sprint(sw["data"]) != "map[position:20]" {
			t.Errorf("the task's switching %v %v", sw, err)
		}
	}
}

// RO-25 A cover that reports only its end, long after the call, counts once;
// a move at the wall hours after a call that changed nothing is its own; a
// position is no event another routine could hang on.
func TestRO25_TheEndOfACallIsNotCountedAgain(t *testing.T) {
	at := daysAgo(1, 9, 0)
	calls := []Call{{At: at, Service: "close_cover", EntityIDs: []string{shutter}, UserID: "u-stefan"}}
	log := []LogEntry{{EntityID: shutter, State: "closed", At: at.Add(25 * time.Second)}}
	if got := described(userActions(log, calls, nil, house()).actions); got != "closed stefan" {
		t.Errorf("a late end: %q", got)
	}
	log[0].At = at.Add(5 * time.Hour)
	if got := described(userActions(log, calls, nil, house()).actions); got != "closed stefan, closed" {
		t.Errorf("hours later: %q", got)
	}
	all := []Action{{EntityID: shutter, Action: "position 20", At: at}, {EntityID: "light.flur", Action: "on", At: at}}
	if got := actionsIn(all, Action{}, at.Add(-time.Minute), at.Add(time.Minute)); strings.Join(got, ",") != "user light.flur → on" {
		t.Errorf("events %v", got)
	}
}

// RO-26 A move between two positions by an automation or a scheduler is no
// candidate, also when a person does the same on some of the days.
func TestRO26_AMoveBetweenPositionsByASchedulerIsNoCandidate(t *testing.T) {
	f := &fakeSource{}
	for n := 1; n <= 7; n++ {
		f.coverLog = append(f.coverLog,
			Call{At: daysAgo(n, 17, 0), Service: "set_cover_position", Position: pos(20), EntityIDs: []string{shutter}, EventType: "automation_triggered", UserID: "u-stefan"},
			Call{At: daysAgo(n, 7, 30), Service: "set_cover_position", Position: pos(100), EntityIDs: []string{shutter}, EventType: "scheduler_triggered"})
		if n <= 5 {
			f.coverLog = append(f.coverLog, Call{At: daysAgo(n, 16, 0), Service: "set_cover_position", Position: pos(20), EntityIDs: []string{shutter}, UserID: "u-stefan"})
		}
	}
	if res := search(t, f); len(res.Dossiers) != 0 {
		t.Errorf("dossiers %+v", res.Dossiers)
	}
}

// Calls that cannot be read do not end the search: it goes on without
// positions and says why (When a step fails).
func TestTheSearchGoesOnWithoutTheCalls(t *testing.T) {
	f := &fakeSource{callErr: errors.New("timed out")}
	for n := 1; n <= 7; n++ {
		f.log = append(f.log, LogEntry{EntityID: "light.flur", State: "on", At: daysAgo(n, 18, 0)})
	}
	res := search(t, f)
	if len(res.Dossiers) != 1 || res.CallsFailed == nil || !strings.Contains(res.CallsFailed.Error(), "timed out") {
		t.Errorf("dossiers %+v, calls %v", res.Dossiers, res.CallsFailed)
	}
}

// RO-28 Coming back from unavailable is no action, nor is going away; a
// switching with a cause right after it is.
func TestRO28_ComingBackFromUnavailableIsNoAction(t *testing.T) {
	f := &fakeSource{}
	for n := 1; n <= 7; n++ {
		at := daysAgo(n, 6, 0)
		for _, id := range []string{"light.flur", shutter} {
			f.log = append(f.log, LogEntry{EntityID: id, State: "unavailable", At: at},
				LogEntry{EntityID: id, State: "unknown", At: at.Add(time.Second)},
				LogEntry{EntityID: id, State: map[bool]string{true: "open", false: "on"}[id == shutter], At: at.Add(2 * time.Second)})
		}
	}
	if res := search(t, f); len(res.Dossiers) != 0 {
		t.Errorf("dossiers %+v", res.Dossiers)
	}
	at := daysAgo(1, 6, 0)
	log := []LogEntry{{EntityID: "light.flur", State: "unavailable", At: at},
		{EntityID: "light.flur", State: "on", At: at.Add(time.Minute), UserID: "u-stefan", EventType: "call_service"}}
	if got := described(userActions(log, nil, nil, house()).actions); got != "on stefan" {
		t.Errorf("switched on after it came back: %q", got)
	}
}

// RO-29 Another integration's schedule counts as an automation, a call
// without a user as nobody's.
func TestRO29_AnotherIntegrationsScheduleCountsAsAnAutomation(t *testing.T) {
	f := &fakeSource{}
	for n := 1; n <= 7; n++ {
		f.log = append(f.log,
			LogEntry{EntityID: "light.flur", State: "on", At: daysAgo(n, 18, 0), EventType: "scheduler_triggered"},
			LogEntry{EntityID: "light.kueche", State: "on", At: daysAgo(n, 18, 0), EventType: "call_service"})
		if n <= 5 {
			f.log = append(f.log, LogEntry{EntityID: "light.flur", State: "on", At: daysAgo(n, 20, 0), UserID: "u-stefan", EventType: "call_service"})
		}
	}
	if res := search(t, f); len(res.Dossiers) != 0 {
		t.Errorf("dossiers %+v", res.Dossiers)
	}
}
