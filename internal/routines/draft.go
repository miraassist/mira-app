package routines

import (
	"fmt"
	"regexp"
	"slices"
	"strings"
)

// Trigger is what a routine hangs on (docs/spec/routines.md, decision 6):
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
	// Wording is the routine in one sentence, for the offer ("Du machst
	// fast jeden Abend um halb elf das Wohnzimmerlicht aus."); Proposal
	// what Mira would do from now on, and why, in one or two spoken
	// sentences ("Ich würde es künftig um halb elf ausschalten, wenn es
	// dunkel ist; dann musst du nicht mehr daran denken.").
	Wording  string `json:"wording"`
	Proposal string `json:"proposal"`
}

// Routine is a routine kept: the dossier's entity and action with the
// model's draft, and whose it is.
type Routine struct {
	Key            string
	Entity, Action string
	// Person is whose it is, "" the house's (decision 7).
	Person string
	Draft  Draft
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
	if _, err := Switching(d.Entity, d.Action); err != nil {
		return err
	}
	if err := checkDays(dr.Days); err != nil {
		return err
	}
	if strings.TrimSpace(dr.Wording) == "" || strings.TrimSpace(dr.Proposal) == "" {
		return fmt.Errorf("wording and proposal are both needed")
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
// hangs on, not its minute (decision 15).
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
// person's when at least half of them are theirs (decision 7).
func (d Dossier) Routine(dr Draft) Routine {
	r := Routine{Key: d.Key(dr.Trigger), Entity: d.Entity, Action: d.Action, Draft: dr}
	n := len(d.Scenes)
	for _, p := range sortedKeys(d.Persons) {
		if c := d.Persons[p]; p != "-" && 2*c >= n && (r.Person == "" || c > d.Persons[r.Person]) {
			r.Person = p
		}
	}
	return r
}

// HangsOn is what a key hangs on, as Dossier.Answered names it: "time",
// "sunset", "event:…".
func HangsOn(key string) string {
	parts := strings.SplitN(key, "|", 3)
	if len(parts) < 3 {
		return ""
	}
	return parts[2]
}
