package routines

import (
	"fmt"
	"strconv"
	"strings"
)

// Ask is the action of an asking task (docs/spec/routines.md, decision 20):
// Mira asks at the satellite of the area or of the person and runs its
// actions on a yes.
const Ask = "mira.ask"

// AskingTask is the automation a yes to a routine's offer saves
// (decision 25): the draft's trigger, its conditions and days, and the
// action mira.ask with the question and the switching to run on a yes.
// Built by code from the draft; the house names the entities behind the
// conditions (workday, persons, weather). A condition or a switching it
// cannot write is an error naming it.
func AskingTask(entity, action, person, area string, d Draft, h House) (map[string]any, error) {
	trigger, err := taskTrigger(d.Trigger)
	if err != nil {
		return nil, err
	}
	var conds []any
	for _, c := range d.Conditions {
		cond, err := taskCondition(c, h)
		if err != nil {
			return nil, err
		}
		conds = append(conds, cond)
	}
	if c := daysCondition(d.Days, h); c != nil {
		conds = append(conds, c)
	}
	yes, err := YesAction(entity, action)
	if err != nil {
		return nil, err
	}
	data := map[string]any{"question": d.Question, "actions": []any{yes}}
	switch {
	case person != "":
		data["person"] = person
	case area != "":
		data["area"] = area
	default:
		return nil, fmt.Errorf("the routine of %s has neither a person nor an area to ask at", entity)
	}
	cfg := map[string]any{
		"alias":       d.Question,
		"description": d.Wording,
		"triggers":    []any{trigger},
		"actions":     []any{map[string]any{"action": Ask, "data": data}},
	}
	if len(conds) > 0 {
		cfg["conditions"] = conds
	}
	return cfg, nil
}

func taskTrigger(t Trigger) (map[string]any, error) {
	switch t.Kind {
	case "time":
		if !clock.MatchString(t.Time) {
			return nil, fmt.Errorf("the time %q is no time of day", t.Time)
		}
		return map[string]any{"trigger": "time", "at": t.Time + ":00"}, nil
	case "sun":
		sign, m := "+", t.Offset
		if m < 0 {
			sign, m = "-", -m
		}
		return map[string]any{"trigger": "sun", "event": t.Sun, "offset": fmt.Sprintf("%s%02d:%02d:00", sign, m/60, m%60)}, nil
	case "event":
		id, state, ok := strings.Cut(strings.TrimPrefix(t.Event, "user "), " → ")
		if !ok || id == "" || state == "" {
			return nil, fmt.Errorf("the event %q is not an entity and its state", t.Event)
		}
		return map[string]any{"trigger": "state", "entity_id": id, "to": state}, nil
	}
	return nil, fmt.Errorf("the trigger %q is none of time, sun, event", t.Kind)
}

// taskCondition writes a condition as the dossier's "always" has it.
func taskCondition(c string, h House) (map[string]any, error) {
	state := func(id, s string) map[string]any {
		return map[string]any{"condition": "state", "entity_id": id, "state": s}
	}
	switch {
	case c == "sun below horizon":
		return state(Sun, "below_horizon"), nil
	case c == "sun above horizon":
		return state(Sun, "above_horizon"), nil
	case (c == "workday" || c == "no workday") && h.Workday != "":
		if c == "workday" {
			return state(h.Workday, "on"), nil
		}
		return state(h.Workday, "off"), nil
	case strings.HasPrefix(c, "weather ") && h.Weather != "":
		return state(h.Weather, strings.TrimPrefix(c, "weather ")), nil
	case strings.HasSuffix(c, " home"):
		if id := h.Persons[strings.TrimSuffix(c, " home")]; id != "" {
			return state(id, "home"), nil
		}
	}
	return nil, fmt.Errorf("the condition %q cannot be written as a condition of Home Assistant", c)
}

// daysCondition is the days' condition; nil for daily. Workdays are the
// workday sensor's when the house has one, else Monday to Friday.
func daysCondition(days string, h House) map[string]any {
	switch days {
	case "", "daily":
		return nil
	case "workdays":
		if h.Workday != "" {
			return map[string]any{"condition": "state", "entity_id": h.Workday, "state": "on"}
		}
		return map[string]any{"condition": "time", "weekday": []any{"mon", "tue", "wed", "thu", "fri"}}
	case "weekends":
		return map[string]any{"condition": "time", "weekday": []any{"sat", "sun"}}
	}
	var list []any
	for _, w := range strings.Split(days, ",") {
		list = append(list, strings.TrimSpace(w))
	}
	return map[string]any{"condition": "time", "weekday": list}
}

// YesAction is the switching that repeats the user action: the action of
// Home Assistant that brings the entity into the state the routine saw.
func YesAction(entity, action string) (map[string]any, error) {
	domain, _, _ := strings.Cut(entity, ".")
	call := func(service string, data map[string]any) map[string]any {
		m := map[string]any{"action": domain + "." + service, "target": map[string]any{"entity_id": entity}}
		if data != nil {
			m["data"] = data
		}
		return m
	}
	switch {
	case domain == "script" && (action == "run" || action == "on"):
		return call("turn_on", nil), nil
	case (domain == "light" || domain == "switch" || domain == "fan" || domain == "climate") && action == "off":
		return call("turn_off", nil), nil
	case (domain == "light" || domain == "switch" || domain == "fan") && action == "on":
		return call("turn_on", nil), nil
	case domain == "cover" && action == "open":
		return call("open_cover", nil), nil
	case domain == "cover" && action == "closed":
		return call("close_cover", nil), nil
	case domain == "cover" && strings.HasPrefix(action, "position "):
		n, err := strconv.Atoi(strings.TrimPrefix(action, "position "))
		if err == nil {
			return call("set_cover_position", map[string]any{"position": n}), nil
		}
	case domain == "lock" && action == "locked":
		return call("lock", nil), nil
	case domain == "lock" && action == "unlocked":
		return call("unlock", nil), nil
	case domain == "climate" && action != "":
		return call("set_hvac_mode", map[string]any{"hvac_mode": action}), nil
	case domain == "alarm_control_panel":
		if s, ok := alarmServices[action]; ok {
			return call(s, nil), nil
		}
	}
	return nil, fmt.Errorf("Mira cannot repeat %q on %s as a task", action, entity)
}

var alarmServices = map[string]string{"armed_away": "alarm_arm_away", "armed_home": "alarm_arm_home",
	"armed_night": "alarm_arm_night", "armed_vacation": "alarm_arm_vacation", "disarmed": "alarm_disarm"}
