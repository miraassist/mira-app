package routines

import (
	"fmt"
	"regexp"
	"slices"
	"strings"
)

// Trigger is what a routine hangs on (docs/spec/routines.md, decision 18):
// a time, the sun with an offset, or an event of its dossier.
type Trigger struct {
	// Kind is "time", "sun" or "event".
	Kind string `json:"kind"`
	// Time is "HH:MM" (kind time).
	Time string `json:"time,omitempty"`
	// Sun is "sunset" or "sunrise", Offset the minutes after it (negative:
	// before) (kind sun).
	Sun    string `json:"sun,omitempty"`
	Offset int    `json:"offset_minutes,omitempty"`
	// Event is one of the dossier's events before the action, as it has it
	// ("binary_sensor.haustuer → on") (kind event).
	Event string `json:"event,omitempty"`
}

// Draft is a routine as the nightly job's model words it, for one dossier
// (routine_found).
type Draft struct {
	Trigger Trigger `json:"trigger"`
	// Conditions are what must hold, each as the dossier's "always" has it
	// ("workday", "stefan home", "sun below horizon").
	Conditions []string `json:"conditions,omitempty"`
	// Days is "daily", "workdays", "weekends" or weekdays ("mon,tue").
	Days string `json:"days"`
	// Wording is the routine in one sentence, for the offer; Offer the
	// offer's question ("Soll ich dich künftig um die Zeit fragen, ob ich es
	// ausmachen soll?"); Question the asking task's question at its moment.
	Wording  string `json:"wording"`
	Offer    string `json:"offer"`
	Question string `json:"question"`
}

// Routine is a routine kept: the dossier's entity and action with the
// model's draft, and whose it is.
type Routine struct {
	Key            string
	Entity, Action string
	// Person is whose it is, "" the house's (decision 8); Voice: found in
	// voice actions, offered at the end of a turn (decision 2).
	Person string
	Voice  bool
	Draft  Draft
	// Moment is the median time of day of its scenes; a switching within
	// MomentMinutes of it repeats the routine (decision 24).
	Moment        string
	MomentMinutes int
	// Area is the entity's area, where its asking task asks when the
	// routine is nobody's.
	Area string
}

// MinMoment is the least distance from a routine's median time that still
// counts as its moment; a wider spread widens it to twice the spread.
const MinMoment = 30

// InMoment says whether the time of day hhmm ("22:40") lies within the
// routine's moment, on the clock (23:50 and 00:10 are 20 minutes apart).
func InMoment(median string, minutes int, hhmm string) bool {
	a, ok1 := clockMinutes(median)
	b, ok2 := clockMinutes(hhmm)
	if !ok1 || !ok2 {
		return false
	}
	d := a - b
	if d < 0 {
		d = -d
	}
	if d > 720 {
		d = 1440 - d
	}
	return d <= minutes
}

func clockMinutes(hhmm string) (int, bool) {
	if !clock.MatchString(hhmm) {
		return 0, false
	}
	return int(hhmm[0]-'0')*600 + int(hhmm[1]-'0')*60 + int(hhmm[3]-'0')*10 + int(hhmm[4]-'0'), true
}

var (
	clock    = regexp.MustCompile(`^([01][0-9]|2[0-3]):[0-5][0-9]$`)
	weekdays = []string{"mon", "tue", "wed", "thu", "fri", "sat", "sun"}
)

// Check checks a draft against its dossier (RO-15): the event and the
// conditions must be in it, the sun only when the dossier has its offset.
// The error says what is wrong and what the dossier offers.
func (d Dossier) Check(dr Draft) error {
	t := dr.Trigger
	switch t.Kind {
	case "time":
		if !clock.MatchString(t.Time) {
			return fmt.Errorf("trigger.time %q is no time of day HH:MM", t.Time)
		}
	case "sun":
		var sp *Spread
		switch t.Sun {
		case "sunset":
			sp = d.Sunset
		case "sunrise":
			sp = d.Sunrise
		default:
			return fmt.Errorf("trigger.sun %q is neither sunset nor sunrise", t.Sun)
		}
		if sp == nil {
			return fmt.Errorf("the dossier of %s has no offset from %s", d.Entity, t.Sun)
		}
	case "event":
		var events []string
		for _, e := range d.Before {
			events = append(events, e.Event)
		}
		if !slices.Contains(events, t.Event) {
			return fmt.Errorf("the event %q is not in the dossier of %s; it has before the action: %s", t.Event, d.Entity,
				listOr(events))
		}
		if strings.HasPrefix(t.Event, "user "+d.Entity+" ") {
			return fmt.Errorf("the event %q is the action itself", t.Event)
		}
	default:
		return fmt.Errorf("trigger.kind %q is none of time, sun, event", t.Kind)
	}
	for _, c := range dr.Conditions {
		if !slices.Contains(d.Always, c) {
			return fmt.Errorf("the condition %q did not hold in every scene of %s; these did: %s", c, d.Entity,
				listOr(d.Always))
		}
	}
	if _, err := YesAction(d.Entity, d.Action); err != nil {
		return err
	}
	if err := checkDays(dr.Days); err != nil {
		return err
	}
	if strings.TrimSpace(dr.Wording) == "" || strings.TrimSpace(dr.Offer) == "" || strings.TrimSpace(dr.Question) == "" {
		return fmt.Errorf("wording, offer and question are all needed")
	}
	return nil
}

func checkDays(days string) error {
	switch days {
	case "daily", "workdays", "weekends":
		return nil
	case "":
		return fmt.Errorf("days is empty; daily, workdays, weekends or weekdays such as mon,tue")
	}
	for _, w := range strings.Split(days, ",") {
		if !slices.Contains(weekdays, strings.TrimSpace(w)) {
			return fmt.Errorf("days %q: %q is none of daily, workdays, weekends, mon to sun", days, w)
		}
	}
	return nil
}

func listOr(list []string) string {
	if len(list) == 0 {
		return "nothing"
	}
	return strings.Join(list, "; ")
}

// Key is a routine's key, the same each night: entity, action and what it
// hangs on, not its minute (decision 9).
func (d Dossier) Key(t Trigger) string {
	on := t.Kind
	switch t.Kind {
	case "sun":
		on = t.Sun
	case "event":
		on = "event:" + t.Event
	}
	return d.Entity + "|" + d.Action + "|" + on
}

// Routine is the draft kept for the dossier: whose it is by its scenes, a
// person's when at least half of them are theirs, and found in voice
// actions when more than half came by voice (decisions 2 and 8).
func (d Dossier) Routine(dr Draft) Routine {
	r := Routine{Key: d.Key(dr.Trigger), Entity: d.Entity, Action: d.Action, Draft: dr, Moment: d.Time.Median,
		MomentMinutes: max(MinMoment, 2*d.Time.Minutes), Area: d.Area}
	n := len(d.Scenes)
	for _, p := range sortedKeys(d.Persons) {
		if c := d.Persons[p]; p != "-" && 2*c >= n && (r.Person == "" || c > d.Persons[r.Person]) {
			r.Person = p
		}
	}
	voice := 0
	for _, s := range d.Scenes {
		if s.Voice {
			voice++
		}
	}
	r.Voice = 2*voice > n
	return r
}
