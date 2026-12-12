package main

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"sort"
	"strings"

	"github.com/miraassist/mira-app/internal/calendar"
	"github.com/miraassist/mira-app/internal/config"
	haws "github.com/miraassist/mira-app/internal/ha/ws"
	"github.com/miraassist/mira-app/internal/skills"
	"github.com/miraassist/mira-app/internal/startools"
	"github.com/miraassist/mira-app/internal/todo"
	"github.com/miraassist/mira-app/internal/tools"
	"github.com/miraassist/mira-app/internal/trace"
)

// Calendars and to-do lists Mira may use: those exposed to Assist
// (docs/spec/calendar.md). What a calendar can do comes from its features.
const (
	calendarCreate = 1 // CalendarEntityFeature.CREATE_EVENT
	calendarDelete = 2 // CalendarEntityFeature.DELETE_EVENT
)

func (a *app) calendarList(ctx context.Context) ([]calendar.Info, error) {
	exposed := a.structure.Snapshot().ExposedEntities
	states, err := a.ha.GetStates(ctx, haws.StateFilter{Domains: []string{"calendar"}})
	if err != nil {
		return nil, err
	}
	var out []calendar.Info
	for _, s := range states {
		if !strings.HasPrefix(s.EntityID, "calendar.") || !exposed[s.EntityID] {
			continue
		}
		f := features(s.Attributes)
		out = append(out, calendar.Info{Entity: s.EntityID, Name: s.FriendlyName(),
			Writable: f&calendarCreate != 0, Deletable: f&calendarDelete != 0})
	}
	return out, nil
}

func (a *app) deleteEvent(ctx context.Context, entity, uid, recurrenceID string) error {
	trace.Add(ctx, trace.Action, "calendar.delete", entity)
	cmd := map[string]any{"type": "calendar/event/delete", "entity_id": entity, "uid": uid}
	if recurrenceID != "" {
		cmd["recurrence_id"] = recurrenceID
	}
	_, err := a.ha.Call(ctx, cmd)
	return err
}

// todoLists are the exposed to-do lists with what they can hold
// (docs/spec/todo-due.md).
func (a *app) todoLists(ctx context.Context) ([]todo.List, error) {
	exposed := a.structure.Snapshot().ExposedEntities
	states, err := a.ha.GetStates(ctx, haws.StateFilter{Domains: []string{"todo"}})
	if err != nil {
		return nil, err
	}
	var out []todo.List
	for _, s := range states {
		if !strings.HasPrefix(s.EntityID, "todo.") || !exposed[s.EntityID] {
			continue
		}
		out = append(out, todo.List{Entity: s.EntityID, Name: s.FriendlyName(), Features: features(s.Attributes)})
	}
	return out, nil
}

// todoItems are a list's open to-dos, from Home Assistant's todo.get_items
// (docs/spec/todo-due.md, Reading).
func (a *app) todoItems(ctx context.Context, entity string) ([]todo.Item, error) {
	trace.Add(ctx, trace.Action, "todo.get_items", entity)
	raw, err := a.ha.CallServiceResponse(ctx, "todo", "get_items",
		map[string]any{"entity_id": entity, "status": "needs_action"})
	if err != nil {
		return nil, err
	}
	var resp map[string]struct {
		Items []todo.Item `json:"items"`
	}
	if err := json.Unmarshal(raw, &resp); err != nil {
		return nil, fmt.Errorf("todo.get_items for %s: %w (answer starts %q)", entity, err, todo.Cut(string(raw), 80))
	}
	return resp[entity].Items, nil
}

// todoAll calls todo.get_items without a status filter: every entry in the
// list's order, for list_walk (docs/spec/list-walk.md).
func (a *app) todoAll(ctx context.Context, entity string) ([]todo.Item, error) {
	trace.Add(ctx, trace.Action, "todo.get_items", entity)
	raw, err := a.ha.CallServiceResponse(ctx, "todo", "get_items", map[string]any{"entity_id": entity})
	if err != nil {
		return nil, err
	}
	var resp map[string]struct {
		Items []todo.Item `json:"items"`
	}
	if err := json.Unmarshal(raw, &resp); err != nil {
		return nil, fmt.Errorf("todo.get_items for %s: %w (answer starts %q)", entity, err, todo.Cut(string(raw), 80))
	}
	return resp[entity].Items, nil
}

func (a *app) walkPlan(ctx context.Context, inv tools.Invocation, request, text string) (string, error) {
	if a.threads == nil {
		return "", errors.New("no threads")
	}
	return a.threads.SetPlan(ctx, inv, todo.WalkSkill, request, text)
}

func (a *app) walkPlanText(ctx context.Context, inv tools.Invocation) string {
	if a.threads == nil {
		return ""
	}
	return a.threads.PlanText(ctx, inv, todo.WalkSkill)
}

func (a *app) walkFinish(ctx context.Context, threadID string) {
	if a.threads != nil {
		a.threads.Finish(ctx, threadID)
	}
}

// checkTodoList is the check "todo_list": an exposed to-do list by name or
// id; "standard" is the only one, or asks which.
func (a *app) checkTodoList(ctx context.Context, value string) (string, error) {
	exposed := a.structure.Snapshot().ExposedEntities
	states, err := a.ha.GetStates(ctx, haws.StateFilter{Domains: []string{"todo"}})
	if err != nil {
		return "", err
	}
	value = strings.TrimSpace(value)
	var lists, names []string
	for _, s := range states {
		if !strings.HasPrefix(s.EntityID, "todo.") || !exposed[s.EntityID] {
			continue
		}
		names = append(names, s.FriendlyName())
		if calendar.IsDefault(value) || strings.EqualFold(value, s.EntityID) || strings.EqualFold(value, s.FriendlyName()) {
			lists = append(lists, s.EntityID)
		}
	}
	switch {
	case len(names) == 0:
		return "", fmt.Errorf("there is no to-do list I may see; in Home Assistant it must be exposed to Assist")
	case len(lists) == 1:
		return lists[0], nil
	case len(lists) == 0:
		return "", fmt.Errorf("there is no list %q; possible: %s", value, strings.Join(names, ", "))
	}
	return "", fmt.Errorf("which list? %s", strings.Join(names, ", "))
}

func features(attrs map[string]any) int {
	f, _ := attrs["supported_features"].(float64)
	return int(f)
}

// ownOf is a person with their own calendar and to-do list: one named like
// the login of their Home Assistant user, else like the person, case and
// spaces aside (byName and listByName by that normal form).
func ownOf(key string, p config.Person, logins, byName, listByName map[string]string) skills.Person {
	norm := func(s string) string { return strings.ToLower(strings.TrimSpace(s)) }
	name := p.Name
	if name == "" {
		name = key
	}
	cal := byName[norm(logins[p.Entity])]
	if cal == "" {
		cal = byName[norm(name)]
	}
	list := listByName[norm(logins[p.Entity])]
	if list == "" {
		list = listByName[norm(name)]
	}
	return skills.Person{Key: key, Name: name, Login: logins[p.Entity], Calendar: cal, List: list, Channel: len(p.Channels) > 0}
}

// turnSpeaker is the speaker of a turn for a Starlark tool's mira.turn()
// (docs/spec/day-overview.md, decision 1): the person by key with their own
// calendar and list, as the jobs find them; empty for a key Mira does not
// know. It reads the calendars and the lists once; one that cannot be read
// leaves its part empty with a log line.
func (a *app) turnSpeaker(ctx context.Context, key string) startools.Speaker {
	p, ok := a.persons()[key]
	if !ok {
		a.log.Info("mira.turn: the speaker is no person Mira knows", "person", key)
		return startools.Speaker{}
	}
	norm := func(s string) string { return strings.ToLower(strings.TrimSpace(s)) }
	byName, listByName := map[string]string{}, map[string]string{}
	cals, err := a.calendarList(ctx)
	if err != nil {
		a.log.Warn("mira.turn: could not read the calendars; the speaker's own calendar stays empty", "person", key, "error", err)
	}
	for _, c := range cals {
		byName[norm(c.Name)] = c.Name
	}
	lists, err := a.todoLists(ctx)
	if err != nil {
		a.log.Warn("mira.turn: could not read the to-do lists; the speaker's own list stays empty", "person", key, "error", err)
	}
	for _, l := range lists {
		listByName[norm(l.Name)] = l.Name
	}
	logins := a.logins(ctx)
	own := ownOf(key, p, logins, byName, listByName)
	parcels := byName[norm("Pakete "+logins[p.Entity])]
	if parcels == "" {
		parcels = byName[norm("Pakete "+own.Name)]
	}
	return startools.Speaker{Person: own.Name, Login: own.Login, Calendar: own.Calendar, Parcels: parcels, List: own.List}
}

// briefingPeople are the persons a per_person skill schedule runs for: those
// a personal message can reach, by a channel of their own or because "alone
// at home is me" lets a satellite count as them. Each with their own
// calendar, by convention one named like the person in Home Assistant ("Ben"
// is Ben's; docs/spec/calendar.md), and their personal profile.
func (a *app) briefingPeople(ctx context.Context) []skills.Person {
	cals, err := a.calendarList(ctx)
	if err != nil {
		a.log.Warn("could not read the calendars for personal schedules", "error", err)
	}
	lists, err := a.todoLists(ctx)
	if err != nil {
		a.log.Warn("could not read the to-do lists for personal schedules", "error", err)
	}
	names := make([]string, len(lists))
	for i, l := range lists {
		names[i] = l.Name
	}
	out := reachablePeople(a.persons(), a.logins(ctx), cals, names)
	for i := range out {
		if p, _, err := a.store.Profile(ctx, out[i].Key); err == nil {
			out[i].Profile = p
		}
	}
	return out
}

// reachablePeople are the persons a personal message reaches, with their
// own calendar and to-do list, if any: one named like the login of their
// Home Assistant user ("stefan"), or like the person ("Stefan Rinke"), case
// and spaces aside. logins is person entity: login; lists are the to-do
// lists' names.
func reachablePeople(persons map[string]config.Person, logins map[string]string, cals []calendar.Info, lists []string) []skills.Person {
	norm := func(s string) string { return strings.ToLower(strings.TrimSpace(s)) }
	byName := map[string]string{}
	for _, c := range cals {
		if n := norm(c.Name); n != "" {
			byName[n] = c.Name
		}
	}
	listByName := map[string]string{}
	for _, l := range lists {
		if n := norm(l); n != "" {
			listByName[n] = l
		}
	}
	var out []skills.Person
	for key, p := range persons {
		if len(p.Channels) == 0 && !p.AloneIsMe {
			continue
		}
		out = append(out, ownOf(key, p, logins, byName, listByName))
	}
	sort.Slice(out, func(i, j int) bool { return out[i].Key < out[j].Key })
	return out
}
