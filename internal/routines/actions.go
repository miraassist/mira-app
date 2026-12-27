package routines

import (
	"fmt"
	"math"
	"sort"
	"strings"
	"time"

	"github.com/miraassist/mira-app/internal/store"
)

// readActions is what userActions read.
type readActions struct {
	actions []Action
	// automated are the switchings something else than a person did, by
	// entity and action.
	automated map[string][]time.Time
	// dropped are the covers' movements without an end that fits.
	dropped int
}

// who caused a switching.
type who int

const (
	byPerson     who = iota // a person, or the device itself (a wall switch)
	byAutomation            // an automation, a script, another integration's schedule
	byNobody                // Mira on her own, a call without a user: counts as nothing
)

// switching is one switching while the logbook is read; a call's can still
// be dropped when its movement is cut short.
type switching struct {
	Action
	who     who
	dropped bool
}

// entity is what is remembered of an entity during the one pass over the
// logbook (decision 20); nothing of it is stored.
type entity struct {
	// away: its last entry was `unavailable` or `unknown`.
	away bool
	// moving is `opening` or `closing` while a cover's movement is under
	// way; start is that entry.
	moving string
	start  LogEntry
	// call is the last action call on the cover whose end has not come;
	// owned says that the movement under way is that call's.
	call  *switching
	owned bool
}

// userActions are the switchings by a person or the device, from the
// logbook and the covers' action calls, with Mira's own put in their place
// (decision 14): one through Mira by voice or Telegram counts once, as hers
// with its person; one of hers in the background not at all. A cover's
// movement is one switching (decisions 19 to 21): with the cause and time of
// its start and the state of its end, or, when a call started it, the
// call's (decision 24).
func userActions(log []LogEntry, calls []Call, own []store.UserAction, h House) readActions {
	r := reader{house: h, own: own, used: make([]bool, len(own)), entities: map[string]*entity{}}
	switched := map[string]bool{}
	for _, id := range h.Switched {
		switched[id] = true
	}
	log = append([]LogEntry(nil), log...)
	sort.SliceStable(log, func(i, j int) bool { return log[i].At.Before(log[j].At) })
	calls = append([]Call(nil), calls...)
	sort.SliceStable(calls, func(i, j int) bool { return calls[i].At.Before(calls[j].At) })
	for len(log) > 0 || len(calls) > 0 {
		// A call comes before what it changed.
		if len(calls) > 0 && (len(log) == 0 || !log[0].At.Before(calls[0].At)) {
			for _, id := range calls[0].EntityIDs {
				if switched[id] {
					r.call(id, calls[0])
				}
			}
			calls = calls[1:]
			continue
		}
		if isCover(log[0].EntityID) {
			r.cover(log[0])
		} else {
			r.entry(log[0])
		}
		log = log[1:]
	}
	out := readActions{automated: map[string][]time.Time{}, dropped: r.dropped}
	for _, s := range r.found {
		switch {
		case s.dropped:
			out.dropped++
		case s.who == byPerson:
			out.actions = append(out.actions, s.Action)
		case s.who == byAutomation:
			k := s.EntityID + "\x00" + s.Action.Action
			out.automated[k] = append(out.automated[k], s.At)
		}
	}
	sort.SliceStable(out.actions, func(i, j int) bool { return out.actions[i].At.Before(out.actions[j].At) })
	return out
}

type reader struct {
	house    House
	own      []store.UserAction
	used     []bool // Mira's switchings already matched
	entities map[string]*entity
	found    []*switching
	dropped  int
}

func (r *reader) entity(id string) *entity {
	e := r.entities[id]
	if e == nil {
		e = &entity{}
		r.entities[id] = e
	}
	return e
}

// add keeps a switching with its cause; Mira's own are matched when they
// lie from lead before to lag after her note.
func (r *reader) add(id, action string, at time.Time, userID, eventType string, lead, lag time.Duration) *switching {
	s := &switching{Action: Action{EntityID: id, Action: action, At: at}}
	switch {
	case eventType != "" && eventType != "call_service":
		s.who = byAutomation
	case eventType == "call_service" && userID == "":
		s.who = byNobody
	default:
		s.Person = r.house.UserPerson[userID]
		if i := mine(r.own, r.used, id, at, lead, lag); i >= 0 {
			r.used[i] = true
			s.Person, s.Voice = r.own[i].Person, true
			if r.own[i].Channel == "background" {
				s.who = byNobody
			}
		}
	}
	r.found = append(r.found, s)
	return s
}

func (r *reader) addEntry(e LogEntry, action string) {
	r.add(e.EntityID, action, e.At, e.UserID, e.EventType, time.Second, ownWindow)
}

func gone(state string) bool { return state == "unavailable" || state == "unknown" }

func isCover(id string) bool { return strings.HasPrefix(id, "cover.") }

// entry reads an entry of anything but a cover. The state an entity comes
// back with after `unavailable` is nobody's switching, unless it has a cause
// (decision 26).
func (r *reader) entry(e LogEntry) {
	s := r.entity(e.EntityID)
	if gone(e.State) {
		s.away = true
		return
	}
	back := s.away && e.EventType == ""
	s.away = false
	if !back {
		r.addEntry(e, e.State)
	}
}

// call reads an action call on a cover: it is the switching, and what the
// logbook says of the movement after it is the call's.
func (r *reader) call(id string, c Call) {
	var action string
	switch c.Service {
	case "open_cover":
		action = "open"
	case "close_cover":
		action = "closed"
	case "set_cover_position":
		if c.Position == nil {
			return
		}
		action = positionAction(*c.Position)
	case "stop_cover":
	default:
		return // `toggle` and the tilts: the logbook tells what it can
	}
	s := r.entity(id)
	if s.moving != "" {
		// The movement under way is cut short: a person's counts as
		// nothing (decision 21), an automation's stays the automation's.
		if s.owned && s.call.who == byPerson {
			s.call.dropped = true
		}
	}
	if action == "" {
		return
	}
	if s.moving != "" && !s.owned {
		r.dropped++
	}
	s.moving = ""
	// Mira notes hers when the call has returned: the call lies before it.
	eventType := c.EventType
	if eventType == "" {
		eventType = "call_service"
	}
	s.call = r.add(id, action, c.At, c.UserID, eventType, ownWindow, time.Second)
}

// positionAction is a position as an action: in steps of 10 as Mira notes
// her own, the ends as `closed` and `open`.
func positionAction(p float64) string {
	switch n := int(math.Round(p/10)) * 10; {
	case n <= 0:
		return "closed"
	case n >= 100:
		return "open"
	default:
		return fmt.Sprintf("position %d", n)
	}
}

// causes says whether a cover's state at a time can be the call's: in its
// direction, at most callWindow after it.
func (s *switching) causes(state string, at time.Time) bool {
	if s == nil || at.Sub(s.At) > callWindow {
		return false
	}
	switch state {
	case "opening", "open":
		return s.Action.Action != "closed"
	case "closing":
		return s.Action.Action != "open"
	case "closed":
		return s.Action.Action == "closed"
	}
	return false
}

// cover reads an entry of a cover: a movement's start is remembered, its end
// makes the switching (decisions 19 to 21).
func (r *reader) cover(e LogEntry) {
	s := r.entity(e.EntityID)
	if gone(e.State) {
		s.away = true
		return
	}
	back := s.away && e.EventType == ""
	s.away = false
	switch e.State {
	case "opening", "closing":
		switch {
		case s.moving == "":
		case !s.owned:
			r.dropped++ // reversed: the first movement has no end
		case s.call.who == byPerson && !s.call.causes(e.State, e.At):
			s.call.dropped = true
		}
		s.owned = s.call.causes(e.State, e.At)
		if !s.owned {
			s.call = nil
		}
		s.moving, s.start = e.State, e
		return
	}
	moving, start, owned := s.moving, s.start, s.owned
	if moving == "" {
		owned = s.call.causes(e.State, e.At)
	} else if owned && moving == "closing" && e.State == "open" && s.call.Action.Action == "closed" && s.call.who == byPerson {
		s.call.dropped = true // stopped halfway, at the cover itself
	}
	s.moving, s.owned, s.call = "", false, nil
	switch {
	case owned: // the call's switching is there already
	case moving == "opening" && e.State == "open", moving == "closing" && e.State == "closed":
		start.EntityID = e.EntityID
		r.addEntry(start, e.State)
	case moving != "":
		r.dropped++ // stopped halfway
	case !back:
		r.addEntry(e, e.State)
	}
}

// mine is the index of Mira's switching that something of the entity at a
// time came from: from lead before her note to lag after it; -1 for none.
func mine(own []store.UserAction, used []bool, id string, at time.Time, lead, lag time.Duration) int {
	for i, o := range own {
		if used[i] || o.EntityID != id {
			continue
		}
		if d := at.Sub(o.At); d >= -lead && d <= lag {
			return i
		}
	}
	return -1
}
