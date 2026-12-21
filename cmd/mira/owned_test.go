package main

import (
	"bytes"
	"log/slog"
	"slices"
	"strings"
	"testing"

	"github.com/miraassist/mira-app/internal/config"
)

// The household of docs/spec/personal-calendars.feature.
var (
	ownPersons = map[string]config.Person{
		"anna": {Name: "Anna", Entity: "person.anna", AloneIsMe: true,
			Calendars: []string{"calendar.anna_privat", "calendar.anna_arbeit", "calendar.anna_ben"}},
		"ben": {Name: "Ben", Entity: "person.ben", Channels: []string{"notify.ben_phone"}},
	}
	ownCalendars = []ownable{{"calendar.anna_privat", "Anna privat"}, {"calendar.anna_arbeit", "Anna Arbeit"},
		{"calendar.anna_ben", "Anna & Ben"}, {"calendar.anna", "Anna"}, {"calendar.ben", "Ben"}, {"calendar.familie", "Familie"}}
)

// OK-01 A choice replaces the convention
func TestOK01_AChoiceReplacesTheConvention(t *testing.T) {
	got, missing := ownOf("anna", ownPersons["anna"], nil, ownCalendars, nil)
	if !slices.Equal(got.Calendars, []string{"Anna privat", "Anna Arbeit", "Anna & Ben"}) || len(missing) != 0 {
		t.Fatalf("Anna's own: %v, missing %v", got.Calendars, missing)
	}
	if o := ownersOf(ownPersons, nil, chosenCalendars, ownable{"calendar.anna", "Anna"}); len(o) != 0 {
		t.Errorf("the calendar named Anna belongs to %v", o)
	}
	// The entity counts, not the name: a renamed calendar stays chosen.
	if o := ownersOf(ownPersons, nil, chosenCalendars, ownable{"calendar.anna_arbeit", "Büro"}); !slices.Equal(o, []string{"anna"}) {
		t.Errorf("a renamed chosen calendar belongs to %v", o)
	}
}

// OK-02 Without a choice the convention stays
func TestOK02_WithoutAChoiceTheConventionStays(t *testing.T) {
	got, _ := ownOf("ben", ownPersons["ben"], nil, ownCalendars, nil)
	if !slices.Equal(got.Calendars, []string{"Ben"}) {
		t.Fatalf("Ben's own: %v", got.Calendars)
	}
	if o := ownersOf(ownPersons, nil, chosenCalendars, ownable{"calendar.ben", "Ben"}); !slices.Equal(o, []string{"ben"}) {
		t.Errorf("owners of Ben: %v", o)
	}
	// Per field: Anna chose calendars but no lists, so her list is hers by its name.
	lists, _ := ownOf("anna", ownPersons["anna"], nil, nil, []ownable{{"todo.anna", "Anna"}, {"todo.einkauf", "Einkauf"}})
	if !slices.Equal(lists.Lists, []string{"Anna"}) {
		t.Errorf("Anna's lists: %v", lists.Lists)
	}
}

// OK-03 (the owners part): a calendar chosen by two persons has both as owners.
func TestOK03_OwnersOfASharedCalendar(t *testing.T) {
	persons := map[string]config.Person{
		"anna": ownPersons["anna"],
		"ben":  {Name: "Ben", Entity: "person.ben", Calendars: []string{"calendar.anna_ben"}},
	}
	if o := ownersOf(persons, nil, chosenCalendars, ownable{"calendar.anna_ben", "Anna & Ben"}); !slices.Equal(o, []string{"anna", "ben"}) {
		t.Fatalf("owners: %v", o)
	}
}

// OK-07 A chosen calendar that is not exposed is left out with a trace
func TestOK07_AChosenCalendarNotExposedIsLeftOutWithATrace(t *testing.T) {
	var exposed []ownable
	for _, c := range ownCalendars {
		if c.Entity != "calendar.anna_arbeit" {
			exposed = append(exposed, c)
		}
	}
	people, missing := reachablePeople(ownPersons, nil, exposed, nil)
	if !slices.Equal(people[0].Calendars, []string{"Anna privat", "Anna & Ben"}) {
		t.Fatalf("Anna's own: %v (the convention must not step in)", people[0].Calendars)
	}
	if !slices.Equal(missing["anna"], []string{"calendar.anna_arbeit"}) || len(missing) != 1 {
		t.Fatalf("missing: %v", missing)
	}
	var log bytes.Buffer
	logMissing(slog.New(slog.NewTextHandler(&log, nil)), "anna", missing["anna"])
	if !strings.Contains(log.String(), "not exposed") || !strings.Contains(log.String(), "person=anna") ||
		!strings.Contains(log.String(), "entity=calendar.anna_arbeit") {
		t.Errorf("log: %s", log.String())
	}
}
