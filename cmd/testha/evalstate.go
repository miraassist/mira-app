package main

import (
	"context"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"time"
)

// snap is the test HA before a scenario run, to put it back afterwards:
// events, to-do items, alarms on devices, entity states, Mira's tasks and alarms.
type snap struct {
	events  map[string]map[string]bool // calendar -> uids
	todos   map[string]map[string]bool // list -> uids
	alarms  map[string]map[string]bool // ESPHome node -> alarm ids
	states  map[string]string
	volumes map[string]float64 // media player -> volume, 0 to 1
	tasks   map[string]bool
}

const (
	snapFrom = -2
	snapTo   = 60
)

func (r *evalRun) snapshot(ctx context.Context, sc Scenario) (snap, error) {
	s := snap{events: map[string]map[string]bool{}, todos: map[string]map[string]bool{}, alarms: map[string]map[string]bool{},
		states: map[string]string{}, tasks: map[string]bool{}}
	cals, lists, err := r.listsInHA(ctx)
	if err != nil {
		return s, err
	}
	from, _ := day(fmt.Sprint(snapFrom))
	to, _ := day(fmt.Sprintf("+%d", snapTo))
	for _, c := range cals {
		evs, err := r.events(ctx, c, from, to)
		if err != nil {
			return s, err
		}
		s.events[c] = map[string]bool{}
		for _, e := range evs {
			s.events[c][e.UID] = true
		}
	}
	for _, l := range lists {
		items, err := r.todoItems(ctx, l)
		if err != nil {
			return s, err
		}
		s.todos[l] = map[string]bool{}
		for _, it := range items {
			s.todos[l][it.UID] = true
		}
	}
	nodes, err := r.alarmNodes(ctx)
	if err != nil {
		return s, err
	}
	for _, n := range nodes {
		alarms, err := r.alarms(ctx, n)
		if err != nil {
			return s, err
		}
		s.alarms[n] = map[string]bool{}
		for _, a := range alarms {
			s.alarms[n][a.ID] = true
		}
	}
	restore := append(keys(sc.Setup.States), sc.Setup.Restore...)
	if sc.Setup.Home != nil {
		restore = append(restore, "input_boolean.sim_da_admin", "input_boolean.sim_da_anna", "input_boolean.sim_da_ben")
	}
	for _, e := range restore {
		var st struct {
			State string `json:"state"`
		}
		if err := r.ha(ctx, "GET", "/api/states/"+e, nil, &st); err != nil {
			return s, err
		}
		s.states[e] = st.State
	}
	s.volumes = map[string]float64{}
	for e := range sc.Setup.Volumes {
		var st entityState
		if err := r.ha(ctx, "GET", "/api/states/"+e, nil, &st); err != nil {
			return s, err
		}
		if st.Attributes.Volume == nil {
			return s, fmt.Errorf("setup.volumes: %s (%s) has no volume", e, st.State)
		}
		s.volumes[e] = *st.Attributes.Volume
	}
	var tpl string
	if err := r.ha(ctx, "POST", "/api/template", map[string]any{"template": `{% for e in label_entities('mira') + label_entities('mira_alarm') %}{{ e }};{% endfor %}`}, &tpl); err != nil {
		return s, err
	}
	for _, e := range strings.Split(tpl, ";") {
		if e != "" {
			s.tasks[e] = true
		}
	}
	return s, nil
}

// restore removes what a run added and sets entities back.
func (r *evalRun) restore(ctx context.Context, s snap) error {
	admin, stop, err := connect(ctx, r.haToken)
	if err != nil {
		return err
	}
	defer stop()
	from, _ := day(fmt.Sprint(snapFrom))
	to, _ := day(fmt.Sprintf("+%d", snapTo))
	var errs []string
	for c, had := range s.events {
		evs, err := r.events(ctx, c, from, to)
		if err != nil {
			errs = append(errs, err.Error())
			continue
		}
		for _, e := range evs {
			if !had[e.UID] {
				if err := call(ctx, admin, map[string]any{"type": "calendar/event/delete", "entity_id": c, "uid": e.UID}, nil); err != nil {
					errs = append(errs, err.Error())
				}
			}
		}
	}
	for l, had := range s.todos {
		items, err := r.todoItems(ctx, l)
		if err != nil {
			errs = append(errs, err.Error())
			continue
		}
		for _, it := range items {
			if !had[it.UID] {
				if err := r.ha(ctx, "POST", "/api/services/todo/remove_item", map[string]any{"entity_id": l, "item": it.UID}, nil); err != nil {
					errs = append(errs, err.Error())
				}
			}
		}
	}
	for n, had := range s.alarms {
		alarms, err := r.alarms(ctx, n)
		if err != nil {
			errs = append(errs, err.Error())
			continue
		}
		for _, a := range alarms {
			if !had[a.ID] {
				if err := r.ha(ctx, "POST", "/api/services/esphome/"+n+"_alarm_delete_id", map[string]any{"id": a.ID}, nil); err != nil {
					errs = append(errs, err.Error())
				}
			}
		}
	}
	for e, level := range s.volumes {
		if err := r.setVolume(ctx, e, level); err != nil {
			errs = append(errs, err.Error())
		}
	}
	for e, state := range s.states {
		if err := r.setState(ctx, e, state); err != nil {
			errs = append(errs, err.Error())
		}
	}
	var tpl string
	if err := r.ha(ctx, "POST", "/api/template", map[string]any{"template": `{% for e in label_entities('mira') + label_entities('mira_alarm') %}{{ e }}={{ state_attr(e, 'id') }};{% endfor %}`}, &tpl); err == nil {
		for _, part := range strings.Split(tpl, ";") {
			if e, id, ok := strings.Cut(part, "="); ok && !s.tasks[e] && id != "None" {
				if err := r.ha(ctx, "DELETE", "/api/config/automation/config/"+id, nil, nil); err != nil {
					errs = append(errs, err.Error())
				}
			}
		}
	}
	if len(errs) > 0 {
		return fmt.Errorf("%s", strings.Join(errs, "; "))
	}
	return nil
}

// setUp puts in what the scenario starts with.
func (r *evalRun) setUp(ctx context.Context, sc Scenario) error {
	body := map[string]any{"facts": sc.Setup.Facts}
	if len(sc.Setup.TalkingPoints) > 0 {
		body["talking_points"] = sc.Setup.TalkingPoints
	}
	if len(sc.Setup.LearningLog) > 0 {
		body["learning_log"] = sc.Setup.LearningLog
	}
	if sc.Setup.RoutineDossiers != "" {
		// The dossiers routine_dossiers gives in this scenario (docs/spec/evals.md,
		// Routines), a JSON file beside the scenarios.
		path := filepath.Join(r.root, "evals", "scenarios", sc.Setup.RoutineDossiers)
		raw, err := os.ReadFile(path)
		if err != nil {
			return fmt.Errorf("the routine dossiers: %w", err)
		}
		if !json.Valid(raw) {
			return fmt.Errorf("the routine dossiers %s are no JSON", path)
		}
		body["routine_dossiers"] = json.RawMessage(raw)
	}
	if err := r.agent(ctx, "POST", "/v1/eval/reset", body, nil); err != nil {
		return err
	}
	if sc.usesRewe() {
		if r.rewe == nil {
			return fmt.Errorf("no korb in this run")
		}
		if err := r.ha(ctx, "GET", "/api/states/"+reweList, nil, nil); err != nil {
			return fmt.Errorf("%s is missing in the test HA; go run ./cmd/testha up creates it: %w", reweList, err)
		}
		if err := r.rewe.start(ctx, sc.Setup.Rewe); err != nil {
			return err
		}
	}
	if sc.checksRemote() {
		// What the fake A2A agent received counts from this run on.
		if err := r.call(ctx, "POST", a2aFakeURL+"/fake/reset", "", nil, nil); err != nil {
			return fmt.Errorf("the fake A2A agent (container mira-test-a2a, testenv/compose.yaml) does not answer: %w", err)
		}
	}
	for _, e := range sc.Setup.Events {
		d, err := day(e.Day)
		if err != nil {
			return err
		}
		data := map[string]any{"entity_id": e.Calendar, "summary": e.Summary}
		if e.Start == "" {
			data["start_date"], data["end_date"] = d.Format("2006-01-02"), d.AddDate(0, 0, 1).Format("2006-01-02")
		} else {
			end := e.End
			if end == "" {
				end = e.Start
			}
			data["start_date_time"] = d.Format("2006-01-02") + " " + e.Start + ":00"
			data["end_date_time"] = d.Format("2006-01-02") + " " + end + ":00"
		}
		if e.Description != "" {
			data["description"] = e.Description
		}
		if err := r.ha(ctx, "POST", "/api/services/calendar/create_event", data, nil); err != nil {
			return err
		}
	}
	for _, t := range sc.Setup.Todo {
		data := map[string]any{"entity_id": t.List, "item": t.Item}
		if t.Due != "" {
			d, err := day(t.Due)
			if err != nil {
				return err
			}
			data["due_date"] = d.Format("2006-01-02")
		}
		if err := r.ha(ctx, "POST", "/api/services/todo/add_item", data, nil); err != nil {
			return err
		}
	}
	for e, v := range sc.Setup.Volumes {
		if err := r.setVolume(ctx, e, v/100); err != nil {
			return err
		}
	}
	for e, state := range sc.Setup.States {
		if err := r.setState(ctx, e, state); err != nil {
			return err
		}
	}
	if err := r.setPersons(ctx, sc.Setup.Persons); err != nil {
		return err
	}
	if sc.Setup.Home != nil {
		for _, p := range []string{"admin", "anna", "ben"} {
			want := "off"
			for _, h := range sc.Setup.Home {
				if strings.EqualFold(h, p) {
					want = "on"
				}
			}
			if err := r.setState(ctx, "input_boolean.sim_da_"+p, want); err != nil {
				return err
			}
		}
		time.Sleep(2 * time.Second) // the sim automation moves the trackers
	}
	return r.seedGitHub(ctx, sc)
}

// setPersons hands the eval service the kept settings with the scenario's
// own calendars and lists over them (docs/spec/evals.md, A person's own
// calendars); none sends nothing.
func (r *evalRun) setPersons(ctx context.Context, persons map[string]SetupPerson) error {
	if len(persons) == 0 {
		return nil
	}
	settings, err := withPersons(r.managed, persons)
	if err != nil {
		return err
	}
	if err := r.agent(ctx, "PUT", "/v1/ui/ha", settings, nil); err != nil {
		return fmt.Errorf("the scenario's persons: %w", err)
	}
	return nil
}

// resetPersons sends the kept settings again after a scenario with persons.
func (r *evalRun) resetPersons(ctx context.Context) error {
	return r.agent(ctx, "PUT", "/v1/ui/ha", r.managed, nil)
}

// withPersons is a copy of the settings with the persons' own calendars and
// lists over theirs; a person the settings do not have is an error.
func withPersons(settings map[string]any, persons map[string]SetupPerson) (map[string]any, error) {
	have, _ := settings["persons"].(map[string]any)
	out := make(map[string]any, len(settings))
	for k, v := range settings {
		out[k] = v
	}
	merged := make(map[string]any, len(have))
	for k, v := range have {
		merged[k] = v
	}
	for key, p := range persons {
		old, ok := have[key].(map[string]any)
		if !ok {
			return nil, fmt.Errorf("setup.persons: the test Mira has no person %q", key)
		}
		person := make(map[string]any, len(old)+2)
		for k, v := range old {
			person[k] = v
		}
		delete(person, "calendars")
		delete(person, "todo_lists")
		if len(p.Calendars) > 0 {
			person["calendars"] = p.Calendars
		}
		if len(p.TodoLists) > 0 {
			person["todo_lists"] = p.TodoLists
		}
		merged[key] = person
	}
	out["persons"] = merged
	return out, nil
}

// setVolume sets a media player's volume, 0 to 1.
func (r *evalRun) setVolume(ctx context.Context, entity string, level float64) error {
	if err := r.ha(ctx, "POST", "/api/services/media_player/volume_set", map[string]any{"entity_id": entity, "volume_level": level}, nil); err != nil {
		return fmt.Errorf("volume of %s: %w", entity, err)
	}
	return nil
}

// setState switches an on/off entity (or a cover) to a state. An entity
// that does not exist is an error: Home Assistant would ignore it silently.
func (r *evalRun) setState(ctx context.Context, entity, state string) error {
	if err := r.ha(ctx, "GET", "/api/states/"+entity, nil, nil); err != nil {
		return fmt.Errorf("%s: %w", entity, err)
	}
	domain, _, _ := strings.Cut(entity, ".")
	service := map[string]string{"on": "turn_on", "off": "turn_off", "open": "open_cover", "closed": "close_cover"}[state]
	if service == "" {
		return nil // not something to switch back
	}
	if domain != "cover" {
		domain = "homeassistant"
	}
	return r.ha(ctx, "POST", "/api/services/"+domain+"/"+service, map[string]any{"entity_id": entity}, nil)
}

func (r *evalRun) listsInHA(ctx context.Context) (cals, lists []string, err error) {
	var tpl string
	if err := r.ha(ctx, "POST", "/api/template", map[string]any{"template": `{% for s in states.calendar %}{{ s.entity_id }};{% endfor %}|{% for s in states.todo %}{{ s.entity_id }};{% endfor %}`}, &tpl); err != nil {
		return nil, nil, err
	}
	c, l, _ := strings.Cut(tpl, "|")
	return split(c), split(l), nil
}

func split(s string) []string {
	var out []string
	for _, p := range strings.Split(s, ";") {
		if p = strings.TrimSpace(p); p != "" {
			out = append(out, p)
		}
	}
	return out
}

type todoItem struct {
	UID     string `json:"uid"`
	Summary string `json:"summary"`
	Due     string `json:"due"`
	Status  string `json:"status"`
}

func (r *evalRun) todoItems(ctx context.Context, list string) ([]todoItem, error) {
	var out struct {
		Response map[string]struct {
			Items []todoItem `json:"items"`
		} `json:"service_response"`
	}
	err := r.ha(ctx, "POST", "/api/services/todo/get_items?return_response", map[string]any{"entity_id": list, "status": []string{"needs_action", "completed"}}, &out)
	return out.Response[list].Items, err
}

type alarm struct {
	ID   string `json:"id"`
	Time string `json:"time"`
}

// miraAlarm is one of Mira's alarms, as its automation's variables say.
type miraAlarm struct{ time, days string }

// miraAlarms are Mira's alarms: the automations labelled "Mira: Wecker"
// (docs/spec/alarm.md), read from Home Assistant's automation config.
func (r *evalRun) miraAlarms(ctx context.Context) ([]miraAlarm, error) {
	var tpl string
	if err := r.ha(ctx, "POST", "/api/template", map[string]any{"template": `{% for e in label_entities('mira_alarm') %}{{ state_attr(e, 'id') }};{% endfor %}`}, &tpl); err != nil {
		return nil, err
	}
	var out []miraAlarm
	for _, id := range strings.Split(tpl, ";") {
		if id == "" || id == "None" {
			continue
		}
		var config struct {
			Variables map[string]any `json:"variables"`
		}
		if err := r.ha(ctx, "GET", "/api/config/automation/config/"+id, nil, &config); err != nil {
			return nil, err
		}
		t, _ := config.Variables["mira_time"].(string)
		d, _ := config.Variables["mira_days"].(string)
		out = append(out, miraAlarm{time: t, days: d})
	}
	return out, nil
}

// alarmNodes are the ESPHome nodes with alarms (a TECHO5 Echo Show).
func (r *evalRun) alarmNodes(ctx context.Context) ([]string, error) {
	var services []struct {
		Domain   string                     `json:"domain"`
		Services map[string]json.RawMessage `json:"services"`
	}
	if err := r.ha(ctx, "GET", "/api/services", nil, &services); err != nil {
		return nil, err
	}
	var out []string
	for _, d := range services {
		if d.Domain != "esphome" {
			continue
		}
		for name := range d.Services {
			// Only the fake devices (testenv/techo5_fake): evals must not
			// depend on real hardware being on.
			if node, ok := strings.CutSuffix(name, "_alarms_list"); ok && strings.HasPrefix(node, "fake_") {
				out = append(out, node)
			}
		}
	}
	return out, nil
}

func (r *evalRun) alarms(ctx context.Context, node string) ([]alarm, error) {
	var out struct {
		Response struct {
			Alarms []alarm `json:"alarms"`
		} `json:"service_response"`
	}
	err := r.ha(ctx, "POST", "/api/services/esphome/"+node+"_alarms_list?return_response", map[string]any{}, &out)
	return out.Response.Alarms, err
}

// checksRemote: a step checks what the fake A2A agent received.
func (sc Scenario) checksRemote() bool {
	for _, st := range sc.Steps {
		for _, c := range st.Expect.Result {
			if c.RemoteReceived != nil {
				return true
			}
		}
	}
	return false
}
