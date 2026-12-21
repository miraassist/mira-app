package main

import (
	"context"
	"log/slog"
	"slices"
	"sort"
	"strings"

	"github.com/miraassist/mira-app/internal/calendar"
	"github.com/miraassist/mira-app/internal/config"
	"github.com/miraassist/mira-app/internal/todo"
)

// A person's own calendars and to-do lists (docs/spec/personal-calendars.md):
// those chosen in their settings, else the ones named like their login, their
// name or their key, case and spaces aside. A calendar may be several
// persons' own.

// ownable is a calendar or a to-do list: its entity and its name.
type ownable struct{ Entity, Name string }

// owns says whether the person key owns it: by their choice (chosen, the
// entities of calendars or todo_lists) when they made one, else by the
// convention (decision 2).
func owns(key string, p config.Person, login string, chosen []string, it ownable) bool {
	if len(chosen) > 0 {
		return slices.ContainsFunc(chosen, func(e string) bool { return strings.EqualFold(strings.TrimSpace(e), it.Entity) })
	}
	norm := func(s string) string { return strings.ToLower(strings.TrimSpace(s)) }
	n := norm(it.Name)
	return n != "" && (n == norm(login) || n == norm(p.Name) || n == norm(key))
}

// ownersOf are the persons who own it, sorted; choose gives a person's
// chosen entities (their calendars or their todo_lists).
func ownersOf(persons map[string]config.Person, logins map[string]string, choose func(config.Person) []string, it ownable) []string {
	var out []string
	for key, p := range persons {
		if owns(key, p, logins[p.Entity], choose(p), it) {
			out = append(out, key)
		}
	}
	sort.Strings(out)
	return out
}

// ownItems are the person's own among items (in their order), and the
// chosen entities that are not among them: not exposed or gone (decision 8).
func ownItems(key string, p config.Person, login string, chosen []string, items []ownable) (own []ownable, missing []string) {
	for _, it := range items {
		if owns(key, p, login, chosen, it) {
			own = append(own, it)
		}
	}
	for _, e := range chosen {
		if !slices.ContainsFunc(items, func(it ownable) bool { return strings.EqualFold(it.Entity, strings.TrimSpace(e)) }) {
			missing = append(missing, e)
		}
	}
	return own, missing
}

func chosenCalendars(p config.Person) []string { return p.Calendars }
func chosenLists(p config.Person) []string     { return p.TodoLists }

// calendarOwners are the persons whose own calendar cal is.
func (a *app) calendarOwners(ctx context.Context, cal calendar.Info) []string {
	return ownersOf(a.persons(), a.logins(ctx), chosenCalendars, ownable{cal.Entity, cal.Name})
}

// listOwners are the persons whose own to-do list l is.
func (a *app) listOwners(ctx context.Context, l todo.List) []string {
	return ownersOf(a.persons(), a.logins(ctx), chosenLists, ownable{l.Entity, l.Name})
}

// personNamed is the person whose login, name or key name is, "" for none:
// for the parcels' calendars "Pakete <login>" (docs/spec/day-overview.md).
func (a *app) personNamed(ctx context.Context, name string) string {
	key, _ := personByOwner(name, a.persons(), a.logins(ctx))
	return key
}

// calendarItems and listItems are the calendars and lists as ownables.
func calendarItems(cals []calendar.Info) []ownable {
	out := make([]ownable, len(cals))
	for i, c := range cals {
		out[i] = ownable{c.Entity, c.Name}
	}
	return out
}

func listItems(lists []todo.List) []ownable {
	out := make([]ownable, len(lists))
	for i, l := range lists {
		out[i] = ownable{l.Entity, l.Name}
	}
	return out
}

// logMissing writes the log line of a chosen calendar or list that is not
// exposed (docs/spec/personal-calendars.md, step 1.1).
func logMissing(log *slog.Logger, person string, missing []string) {
	for _, e := range missing {
		log.Warn("a chosen calendar or to-do list is not exposed; it is left out of the person's own", "person", person, "entity", e)
	}
}

// itemNames are the ownables' names.
func itemNames(items []ownable) []string {
	out := make([]string, len(items))
	for i, it := range items {
		out[i] = it.Name
	}
	return out
}
