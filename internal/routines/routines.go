// Package routines finds candidates for routines and lays out their scenes
// for the nightly job's model (docs/spec/routines.md, step 2): the user
// actions from Home Assistant's logbook and Mira's own switchings, each with
// what surrounded it in the recorder, grouped into dossiers with what the
// code counted. Counting is code; whether a candidate is a routine, the
// model decides.
package routines

import (
	"context"
	"fmt"
	"math"
	"sort"
	"strings"
	"time"

	haws "github.com/miraassist/mira-app/internal/ha/ws"
	"github.com/miraassist/mira-app/internal/store"
)

// The numbers of decisions 6, 11, 12 and 13.
const (
	// Window is how far back the search reads, at most.
	Window = 42 * 24 * time.Hour
	// MinReach is what the recorder should keep; less makes the repair.
	MinReach = 21 * 24 * time.Hour
	// MinDays is on how many days a candidate's action came.
	MinDays = 5
	// MaxScenes is the newest scenes a dossier keeps.
	MaxScenes = 30
	// MaxDossiers is how many dossiers a night hands to the model.
	MaxDossiers = 20
	// Before is how long before a user action its scene looks back.
	Before = 15 * time.Minute
	// logbookPart is how much of the window one logbook call reads: six
	// weeks in one call did not come within its time at night (decision 18).
	logbookPart = 24 * time.Hour
	// logbookLead is how much earlier a part's call begins: Home Assistant
	// names a cause only when it lies in the same call. The entries of the
	// lead belong to the part before and are dropped.
	logbookLead = time.Hour
	// ownWindow is how long after one of Mira's calls a logbook entry of
	// the same entity counts as hers (decision 14).
	ownWindow = 5 * time.Second
	// callWindow is how long after an action call a cover's state change can
	// be that call's (decision 24): a safety net, for a cover without
	// `opening` and `closing` reports only its end.
	callWindow = 3 * time.Minute
)

// LogEntry is one entry of Home Assistant's logbook for an entity
// (`logbook/get_events`, state table rows 1 to 4).
type LogEntry struct {
	EntityID, State string
	At              time.Time
	// UserID is context_user_id; EventType context_event_type
	// ("call_service", "automation_triggered", "script_started"), empty for
	// a change the device made itself.
	UserID, EventType string
}

// Call is one recorded action call on covers (`logbook/get_action_calls`,
// state table row 12).
type Call struct {
	At        time.Time
	Service   string // "open_cover", "set_cover_position", …
	EntityIDs []string
	Position  *float64 // of set_cover_position
	// UserID and EventType say who called, as in a LogEntry.
	UserID, EventType string
}

// Source is what the search reads from Home Assistant, filtered at the
// source.
type Source interface {
	Logbook(ctx context.Context, ids []string, start, end time.Time) ([]LogEntry, error)
	// CoverCalls are the recorded action calls of the domain cover, their
	// targets resolved to entities (decision 24).
	CoverCalls(ctx context.Context, start, end time.Time) ([]Call, error)
	// History is the states of ids between start and end; the first of an
	// entity is its state at start when the recorder has it.
	History(ctx context.Context, ids []string, start, end time.Time) (map[string][]haws.Change, error)
}

// House is what the search needs to know of the house, built by the caller
// from the registries, the states and the configuration.
type House struct {
	// Switched are the entities of decision 5 (the domains, without media
	// players and without the label "Mira: nicht überwachen").
	Switched []string
	// Names and Areas name an entity and its area for the model.
	Names, Areas map[string]string
	// UserPerson maps a Home Assistant user to Mira's person key.
	UserPerson map[string]string
	// Persons are the person entities by Mira's person key.
	Persons map[string]string
	// Openings are doors and windows; Motion the motion sensors by area;
	// Lux an illuminance sensor by area; Media the media players.
	Openings []string
	Motion   map[string][]string
	Lux      map[string]string
	Media    []string
	// Weather and Workday are an entity each, "" for none.
	Weather, Workday string
	Location         *time.Location
}

// Sun is Home Assistant's sun; its changes are the sunsets and sunrises.
const Sun = "sun.sun"

// Action is one user action: a person's switching, by hand or through Mira.
type Action struct {
	EntityID, Action string
	At               time.Time
	// Person is Mira's person key, "" when Home Assistant names no user
	// (the device itself) and Mira did not know who spoke.
	Person string
	// Voice: it came through Mira (by voice or Telegram).
	Voice bool
}

// Scene is one user action with what surrounded it (decision 11).
type Scene struct {
	At      string `json:"at"` // local time, "2006-01-02 15:04 Mon"
	Person  string `json:"person,omitempty"`
	Voice   bool   `json:"by_voice,omitempty"`
	Workday *bool  `json:"workday,omitempty"`
	// Sunset and Sunrise are the minutes after that day's sunset and
	// sunrise (negative: before).
	Sunset  *int     `json:"minutes_after_sunset,omitempty"`
	Sunrise *int     `json:"minutes_after_sunrise,omitempty"`
	Home    []string `json:"home,omitempty"`
	Lux     *float64 `json:"lux,omitempty"`
	// Sun is sun.sun's state at the action: "below_horizon" is dark where
	// no illuminance sensor tells (decision 11).
	Sun     string `json:"sun,omitempty"`
	Weather string `json:"weather,omitempty"`
	// Before are the changes in the 15 minutes before: "binary_sensor.haustuer → on".
	Before []string `json:"before,omitempty"`
}

// Spread is a median and how far the values lie from it (the median of
// their distances), in minutes.
type Spread struct {
	Median  string `json:"median"`
	Minutes int    `json:"spread_minutes"`
}

// Event is a change that came before the action in many scenes.
type Event struct {
	Event string `json:"event"`
	// Scenes is in how many scenes it came in the 15 minutes before;
	// Controls in how many of the control windows (the same time on a day
	// without the action).
	Scenes   int `json:"in_scenes"`
	Controls int `json:"in_controls"`
}

// Dossier is a candidate with its scenes and what the code counted.
type Dossier struct {
	Entity string `json:"entity"`
	Name   string `json:"name,omitempty"`
	Area   string `json:"area,omitempty"`
	Action string `json:"action"`
	Days   int    `json:"days"`
	// Weekdays counts the scenes by weekday, Sunday first.
	Weekdays [7]int         `json:"weekdays"`
	Persons  map[string]int `json:"persons,omitempty"`
	Time     Spread         `json:"time_of_day"`
	Sunset   *Spread        `json:"after_sunset,omitempty"`
	Sunrise  *Spread        `json:"after_sunrise,omitempty"`
	// Always is what held in every scene ("workday", "anna home",
	// "sun below horizon", "weather rainy").
	Always []string `json:"always,omitempty"`
	// LuxRange is the lowest and highest brightness seen.
	LuxRange []float64 `json:"lux_range,omitempty"`
	Before   []Event   `json:"before,omitempty"`
	// Controls is how many control windows were read.
	Controls int `json:"controls"`
	// Answered is what of this entity and action was already answered, by
	// what it hangs on: "no: time" (declined), "task: event:…" (a task),
	// "cannot: sunset" (no task could be drafted) (decision 11).
	Answered []string `json:"already_answered,omitempty"`
	Scenes   []Scene  `json:"scenes"`
}

// Result is a night's search.
type Result struct {
	Dossiers []Dossier
	// Reach is how far back the recorder has states; Short when it is
	// less than MinReach (the repair, decision 12).
	Reach time.Duration
	Short bool
	// Waiting are the candidates beyond MaxDossiers.
	Waiting int
	// Dropped are the covers' movements without an end that fits (decision
	// 21).
	Dropped int
	// CallsFailed is why the covers' action calls could not be read, nil
	// when they were: the search then goes on without positions.
	CallsFailed error
	// Skipped are scenes whose history could not be read: entity and time.
	Skipped []string
}

// Search reads the window up to now and builds the night's dossiers. own
// are Mira's switchings of the window (store.UserActions); answered names
// what of an entity and action was already answered (Dossier.Answered), nil
// for nothing. A history call that fails for one scene leaves the scene out
// (Result.Skipped); a logbook or sun call that fails ends the search with
// the error.
func Search(ctx context.Context, src Source, h House, own []store.UserAction, now time.Time,
	answered func(entity, action string) []string) (Result, error) {
	start := now.Add(-Window)
	var res Result
	sun, err := src.History(ctx, []string{Sun}, start, now)
	if err != nil {
		return res, fmt.Errorf("the sun's history: %w", err)
	}
	if changes := sun[Sun]; len(changes) > 0 {
		res.Reach = now.Sub(changes[0].At)
	}
	res.Short = res.Reach < MinReach
	log, err := logbook(ctx, src, h, start, now)
	if err != nil {
		return res, err
	}
	var calls []Call
	if h.hasCovers() {
		if calls, res.CallsFailed = coverCalls(ctx, src, h, start, now); res.CallsFailed != nil {
			calls = nil // half of them would tell half of the days
		}
	}
	read := userActions(log, calls, own, h)
	actions, automated := read.actions, read.automated
	res.Dropped = read.dropped
	type key struct{ entity, action string }
	groups := map[key][]Action{}
	for _, a := range actions {
		k := key{a.EntityID, a.Action}
		groups[k] = append(groups[k], a)
	}
	var cands []key
	days := map[key]int{}
	for k, list := range groups {
		d := dayCount(list, h.loc())
		if d < MinDays {
			continue
		}
		// Already done by an automation on most of these days (decision 9).
		if 2*automatedDays(automated[k.entity+"\x00"+k.action], list, h.loc()) >= d {
			continue
		}
		days[k] = d
		cands = append(cands, k)
	}
	sort.Slice(cands, func(i, j int) bool {
		if days[cands[i]] != days[cands[j]] {
			return days[cands[i]] > days[cands[j]]
		}
		return cands[i].entity+cands[i].action < cands[j].entity+cands[j].action
	})
	if len(cands) > MaxDossiers {
		res.Waiting = len(cands) - MaxDossiers
		cands = cands[:MaxDossiers]
	}
	sunsets, sunrises := sunTimes(sun[Sun])
	for _, k := range cands {
		d, skipped := dossier(ctx, src, h, groups[k], actions, sun[Sun], sunsets, sunrises, days[k])
		res.Skipped = append(res.Skipped, skipped...)
		if answered != nil {
			d.Answered = answered(k.entity, k.action)
		}
		if len(d.Scenes) > 0 {
			res.Dossiers = append(res.Dossiers, d)
		}
	}
	return res, nil
}

// logbook reads the switched entities' entries between start and end, one
// call per logbookPart, oldest first. A call that fails ends the search:
// with a day missing, the counted days would be wrong.
func logbook(ctx context.Context, src Source, h House, start, end time.Time) ([]LogEntry, error) {
	var out []LogEntry
	err := parts(start, end, func(from, to time.Time) error {
		part, err := src.Logbook(ctx, h.Switched, from.Add(-logbookLead), to)
		if err != nil {
			return fmt.Errorf("the logbook of %d entities from %s to %s: %w", len(h.Switched),
				from.In(h.loc()).Format(time.RFC3339), to.In(h.loc()).Format(time.RFC3339), err)
		}
		for _, e := range part {
			if within(e.At, from, to, end) {
				out = append(out, e)
			}
		}
		return nil
	})
	return out, err
}

// coverCalls reads the covers' action calls between start and end, one call
// per logbookPart. Home Assistant finds a call's cause outside of the part
// too, so it needs no lead.
func coverCalls(ctx context.Context, src Source, h House, start, end time.Time) ([]Call, error) {
	var out []Call
	err := parts(start, end, func(from, to time.Time) error {
		part, err := src.CoverCalls(ctx, from, to)
		if err != nil {
			return fmt.Errorf("the covers' action calls from %s to %s: %w",
				from.In(h.loc()).Format(time.RFC3339), to.In(h.loc()).Format(time.RFC3339), err)
		}
		for _, c := range part {
			if within(c.At, from, to, end) {
				out = append(out, c)
			}
		}
		return nil
	})
	return out, err
}

// parts calls read for each logbookPart between start and end.
func parts(start, end time.Time, read func(from, to time.Time) error) error {
	for from := start; from.Before(end); from = from.Add(logbookPart) {
		to := from.Add(logbookPart)
		if to.After(end) {
			to = end
		}
		if err := read(from, to); err != nil {
			return err
		}
	}
	return nil
}

// within says whether at belongs to the part from from to to, and not to
// the one before or after; the last part has its end too.
func within(at, from, to, end time.Time) bool {
	return !at.Before(from) && (at.Before(to) || !to.Before(end))
}

func (h House) hasCovers() bool {
	for _, id := range h.Switched {
		if isCover(id) {
			return true
		}
	}
	return false
}

func (h House) loc() *time.Location {
	if h.Location == nil {
		return time.UTC
	}
	return h.Location
}

func dayCount(list []Action, loc *time.Location) int {
	days := map[string]bool{}
	for _, a := range list {
		days[a.At.In(loc).Format("2006-01-02")] = true
	}
	return len(days)
}

// automatedDays is on how many of the actions' days an automation did the
// same.
func automatedDays(times []time.Time, list []Action, loc *time.Location) int {
	days := map[string]bool{}
	for _, a := range list {
		days[a.At.In(loc).Format("2006-01-02")] = true
	}
	hit := map[string]bool{}
	for _, t := range times {
		if d := t.In(loc).Format("2006-01-02"); days[d] {
			hit[d] = true
		}
	}
	return len(hit)
}

// sunTimes are the sunsets (above → below the horizon) and sunrises.
func sunTimes(changes []haws.Change) (sunsets, sunrises []time.Time) {
	for i := 1; i < len(changes); i++ {
		switch {
		case changes[i-1].State == "above_horizon" && changes[i].State == "below_horizon":
			sunsets = append(sunsets, changes[i].At)
		case changes[i-1].State == "below_horizon" && changes[i].State == "above_horizon":
			sunrises = append(sunrises, changes[i].At)
		}
	}
	return sunsets, sunrises
}

// offset is the minutes from the event of the same local day to t; nil when
// that day has none.
func offset(t time.Time, events []time.Time, loc *time.Location) *int {
	day := t.In(loc).Format("2006-01-02")
	for _, e := range events {
		if e.In(loc).Format("2006-01-02") == day {
			m := int(math.Round(t.Sub(e).Minutes()))
			return &m
		}
	}
	return nil
}

// contextIDs are the entities a scene reads around an action in area.
func (h House) contextIDs(area string) []string {
	ids := append([]string(nil), h.Openings...)
	ids = append(ids, h.Media...)
	ids = append(ids, h.Motion[area]...)
	for _, p := range sortedKeys(h.Persons) {
		ids = append(ids, h.Persons[p])
	}
	for _, id := range []string{h.Lux[area], h.Weather, h.Workday} {
		if id != "" {
			ids = append(ids, id)
		}
	}
	return ids
}

// dossier builds a candidate's scenes (the newest MaxScenes) and counts.
// Each scene reads its 15 minutes before, and a control window at the same
// time the day before, when the action did not come then.
func dossier(ctx context.Context, src Source, h House, list, all []Action, sun []haws.Change, sunsets, sunrises []time.Time,
	days int) (Dossier, []string) {
	loc := h.loc()
	first := list[0]
	d := Dossier{Entity: first.EntityID, Name: h.Names[first.EntityID], Area: h.Areas[first.EntityID],
		Action: first.Action, Days: days, Persons: map[string]int{}}
	if len(list) > MaxScenes {
		list = list[len(list)-MaxScenes:]
	}
	ids := h.contextIDs(h.Areas[first.EntityID])
	var skipped []string
	sceneEvents := map[string]int{}
	controlEvents := map[string]int{}
	var times, sunsetOff, sunriseOff []int
	var always map[string]bool
	for _, a := range list {
		states, err := src.History(ctx, ids, a.At.Add(-Before), a.At)
		if err != nil {
			skipped = append(skipped, fmt.Sprintf("%s %s: %v", a.EntityID, a.At.In(loc).Format(time.RFC3339), err))
			continue
		}
		s := Scene{At: a.At.In(loc).Format("2006-01-02 15:04 Mon"), Person: a.Person, Voice: a.Voice,
			Sunset: offset(a.At, sunsets, loc), Sunrise: offset(a.At, sunrises, loc)}
		local := a.At.In(loc)
		d.Weekdays[local.Weekday()]++
		times = append(times, local.Hour()*60+local.Minute())
		if s.Sunset != nil {
			sunsetOff = append(sunsetOff, *s.Sunset)
		}
		if s.Sunrise != nil {
			sunriseOff = append(sunriseOff, *s.Sunrise)
		}
		key := a.Person
		if key == "" {
			key = "-"
		}
		d.Persons[key]++
		held := map[string]bool{}
		if h.Workday != "" {
			if st, ok := last(states[h.Workday]); ok {
				w := st == "on"
				s.Workday = &w
				if w {
					held["workday"] = true
				} else {
					held["no workday"] = true
				}
			}
		}
		for _, p := range sortedKeys(h.Persons) {
			if st, ok := last(states[h.Persons[p]]); ok && st == "home" {
				s.Home = append(s.Home, p)
				held[p+" home"] = true
			}
		}
		if id := h.Lux[h.Areas[a.EntityID]]; id != "" {
			if st, ok := last(states[id]); ok {
				var v float64
				if _, err := fmt.Sscan(st, &v); err == nil {
					s.Lux = &v
					if len(d.LuxRange) == 0 {
						d.LuxRange = []float64{v, v}
					}
					d.LuxRange[0], d.LuxRange[1] = math.Min(d.LuxRange[0], v), math.Max(d.LuxRange[1], v)
				}
			}
		}
		if st := stateAt(sun, a.At); st != "" {
			s.Sun = st
			held["sun "+strings.ReplaceAll(st, "_", " ")] = true
		}
		if h.Weather != "" {
			if st, ok := last(states[h.Weather]); ok {
				s.Weather = st
				held["weather "+st] = true
			}
		}
		events := changesIn(states, a.At.Add(-Before), a.At)
		events = append(events, actionsIn(all, a, a.At.Add(-Before), a.At)...)
		s.Before = events
		for _, e := range uniq(events) {
			sceneEvents[e]++
		}
		if always == nil {
			always = held
		} else {
			for k := range always {
				if !held[k] {
					delete(always, k)
				}
			}
		}
		d.Scenes = append(d.Scenes, s)
		// The control window: the same time the day before, if the action
		// did not come then.
		ctrl := a.At.Add(-24 * time.Hour)
		if !cameNear(list, ctrl) {
			if cs, err := src.History(ctx, ids, ctrl.Add(-Before), ctrl); err == nil {
				d.Controls++
				ev := changesIn(cs, ctrl.Add(-Before), ctrl)
				ev = append(ev, actionsIn(all, Action{}, ctrl.Add(-Before), ctrl)...)
				for _, e := range uniq(ev) {
					controlEvents[e]++
				}
			} else {
				skipped = append(skipped, fmt.Sprintf("%s control %s: %v", a.EntityID, ctrl.In(loc).Format(time.RFC3339), err))
			}
		}
	}
	d.Time = circularSpread(times)
	if len(sunsetOff) > 0 {
		sp := linearSpread(sunsetOff)
		d.Sunset = &sp
	}
	if len(sunriseOff) > 0 {
		sp := linearSpread(sunriseOff)
		d.Sunrise = &sp
	}
	d.Always = sortedKeys(always)
	// What came before in at least half of the scenes.
	for e, n := range sceneEvents {
		if 2*n >= len(d.Scenes) {
			d.Before = append(d.Before, Event{Event: e, Scenes: n, Controls: controlEvents[e]})
		}
	}
	sort.Slice(d.Before, func(i, j int) bool {
		if d.Before[i].Scenes != d.Before[j].Scenes {
			return d.Before[i].Scenes > d.Before[j].Scenes
		}
		return d.Before[i].Event < d.Before[j].Event
	})
	return d, skipped
}

// stateAt is the state changes give at t, "" before the first.
func stateAt(changes []haws.Change, t time.Time) string {
	st := ""
	for _, c := range changes {
		if c.At.After(t) {
			break
		}
		st = c.State
	}
	return st
}

// last is the state an entity had at the end of the window.
func last(changes []haws.Change) (string, bool) {
	if len(changes) == 0 {
		return "", false
	}
	return changes[len(changes)-1].State, true
}

// changesIn are the changes after start (the first entry at start is the
// state the window began with, no change).
func changesIn(states map[string][]haws.Change, start, end time.Time) []string {
	var out []string
	for _, id := range sortedKeys(states) {
		for i, c := range states[id] {
			if i == 0 && !c.At.After(start) {
				continue
			}
			if c.At.After(start) && !c.At.After(end) {
				out = append(out, id+" → "+c.State)
			}
		}
	}
	return out
}

// actionsIn are the other user actions between start and end. A cover's
// position is left out: no state trigger sees it, so nothing could hang on
// it (decision 24).
func actionsIn(all []Action, self Action, start, end time.Time) []string {
	var out []string
	for _, a := range all {
		if strings.HasPrefix(a.Action, "position ") {
			continue
		}
		if a.At.After(start) && a.At.Before(end) && !(a.EntityID == self.EntityID && a.At.Equal(self.At)) {
			out = append(out, "user "+a.EntityID+" → "+a.Action)
		}
	}
	return out
}

// cameNear says whether the action came within an hour of t.
func cameNear(list []Action, t time.Time) bool {
	for _, a := range list {
		if d := a.At.Sub(t); d > -time.Hour && d < time.Hour {
			return true
		}
	}
	return false
}

func uniq(list []string) []string {
	seen := map[string]bool{}
	var out []string
	for _, s := range list {
		if !seen[s] {
			seen[s] = true
			out = append(out, s)
		}
	}
	return out
}

func sortedKeys[V any](m map[string]V) []string {
	out := make([]string, 0, len(m))
	for k := range m {
		out = append(out, k)
	}
	sort.Strings(out)
	return out
}

// circularSpread is the median time of day (the one closest to all on the
// clock) and the median distance to it, so 23:50 and 00:10 lie 20 minutes
// apart.
func circularSpread(mins []int) Spread {
	if len(mins) == 0 {
		return Spread{}
	}
	dist := func(a, b int) int {
		d := a - b
		if d < 0 {
			d = -d
		}
		if d > 720 {
			d = 1440 - d
		}
		return d
	}
	best, bestSum := mins[0], math.MaxInt
	for _, c := range mins {
		sum := 0
		for _, m := range mins {
			sum += dist(c, m)
		}
		if sum < bestSum {
			best, bestSum = c, sum
		}
	}
	ds := make([]int, len(mins))
	for i, m := range mins {
		ds[i] = dist(best, m)
	}
	return Spread{Median: fmt.Sprintf("%02d:%02d", best/60, best%60), Minutes: median(ds)}
}

// linearSpread is the median of offsets in minutes and the median distance.
func linearSpread(vals []int) Spread {
	m := median(vals)
	ds := make([]int, len(vals))
	for i, v := range vals {
		ds[i] = int(math.Abs(float64(v - m)))
	}
	return Spread{Median: fmt.Sprintf("%+d", m), Minutes: median(ds)}
}

func median(vals []int) int {
	s := append([]int(nil), vals...)
	sort.Ints(s)
	return s[len(s)/2]
}

// Describe is a line for the log.
func (r Result) Describe() string {
	var b strings.Builder
	fmt.Fprintf(&b, "dossiers=%d waiting=%d reach_days=%.0f short=%v skipped=%d movements_dropped=%d",
		len(r.Dossiers), r.Waiting, r.Reach.Hours()/24, r.Short, len(r.Skipped), r.Dropped)
	return b.String()
}
