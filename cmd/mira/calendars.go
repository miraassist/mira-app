package main

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"maps"
	"slices"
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
// id; "default" is the only one, or asks which.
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

// ownOf is a person with their own calendars and to-do lists
// (docs/spec/personal-calendars.md): the chosen ones that are exposed, else
// those named like their login, name or key; missing are the chosen ones that
// are not exposed.
func ownOf(key string, p config.Person, logins map[string]string, cals, lists []ownable) (person skills.Person, missing []string) {
	name := p.Name
	if name == "" {
		name = key
	}
	login := logins[p.Entity]
	ownCals, missCals := ownItems(key, p, login, p.Calendars, cals)
	ownLists, missLists := ownItems(key, p, login, p.TodoLists, lists)
	return skills.Person{Key: key, Name: name, Login: login, Calendars: itemNames(ownCals), Lists: itemNames(ownLists),
		Channel: len(p.Channels) > 0}, append(missCals, missLists...)
}

// turnSpeaker is the speaker of a turn for a Starlark tool's mira.turn()
// (docs/spec/day-overview.md, decision 1): the person by key with their own
// calendars and lists, as the jobs find them; empty for a key Mira does not
// know. It reads the calendars and the lists once; one that cannot be read
// leaves its part empty with a log line.
func (a *app) turnSpeaker(ctx context.Context, key string) startools.Speaker {
	p, ok := a.persons()[key]
	if !ok {
		a.log.Info("mira.turn: the speaker is no person Mira knows", "person", key)
		return startools.Speaker{}
	}
	norm := func(s string) string { return strings.ToLower(strings.TrimSpace(s)) }
	cals, err := a.calendarList(ctx)
	if err != nil {
		a.log.Warn("mira.turn: could not read the calendars; the speaker's own calendars stay empty", "person", key, "error", err)
	}
	lists, err := a.todoLists(ctx)
	if err != nil {
		a.log.Warn("mira.turn: could not read the to-do lists; the speaker's own lists stay empty", "person", key, "error", err)
	}
	logins := a.logins(ctx)
	own, missing := ownOf(key, p, logins, calendarItems(cals), listItems(lists))
	logMissing(a.log, key, missing)
	byName := map[string]string{}
	for _, c := range cals {
		byName[norm(c.Name)] = c.Name
	}
	parcels := byName[norm("Pakete "+logins[p.Entity])]
	if parcels == "" {
		parcels = byName[norm("Pakete "+own.Name)]
	}
	sp := startools.Speaker{Person: own.Name, Login: own.Login, Calendars: own.Calendars, Parcels: parcels, Lists: own.Lists}
	if len(own.Calendars) > 0 {
		sp.Calendar = own.Calendars[0]
	}
	if len(own.Lists) > 0 {
		sp.List = own.Lists[0]
	}
	return sp
}

// foreignCalendars are the calendars person may not read
// (docs/spec/personal-calendars.md, decision 14); none when they cannot be
// read, which the read of the calendars itself then reports.
func (a *app) foreignCalendars(ctx context.Context, person string) []string {
	if a.calendar == nil {
		return nil
	}
	out, err := a.calendar.Foreign(ctx, person)
	if err != nil {
		a.log.Warn("mira.turn: could not read the calendars; no calendar is marked foreign, the reads themselves refuse them", "person", person, "error", err)
	}
	return out
}

// briefingPeople are the persons a per_person skill schedule runs for: those
// a personal message can reach, by a channel of their own or because "alone
// at home is me" lets a satellite count as them. Each with their own
// calendars and lists (docs/spec/personal-calendars.md) and their personal
// profile.
func (a *app) briefingPeople(ctx context.Context) []skills.Person {
	cals, err := a.calendarList(ctx)
	if err != nil {
		a.log.Warn("could not read the calendars for personal schedules", "error", err)
	}
	lists, err := a.todoLists(ctx)
	if err != nil {
		a.log.Warn("could not read the to-do lists for personal schedules", "error", err)
	}
	out, missing := reachablePeople(a.persons(), a.logins(ctx), calendarItems(cals), listItems(lists))
	for _, key := range slices.Sorted(maps.Keys(missing)) {
		logMissing(a.log, key, missing[key])
	}
	for i := range out {
		if p, _, err := a.store.Profile(ctx, out[i].Key); err == nil {
			out[i].Profile = p
		}
	}
	return out
}

// reachablePeople are the persons a personal message reaches, with their
// own calendars and to-do lists (ownOf); missing are, per person, the chosen
// ones that are not exposed.
func reachablePeople(persons map[string]config.Person, logins map[string]string, cals, lists []ownable) ([]skills.Person, map[string][]string) {
	var out []skills.Person
	missing := map[string][]string{}
	for key, p := range persons {
		if len(p.Channels) == 0 && !p.AloneIsMe {
			continue
		}
		own, miss := ownOf(key, p, logins, cals, lists)
		out = append(out, own)
		if len(miss) > 0 {
			missing[key] = miss
		}
	}
	sort.Slice(out, func(i, j int) bool { return out[i].Key < out[j].Key })
	return out, missing
}
