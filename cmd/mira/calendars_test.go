package main

import (
	"slices"
	"strings"
	"testing"

	"github.com/miraassist/mira-app/internal/config"
)

// Personal schedules run for whom a personal message reaches (a channel, or
// "alone at home is me"). Their own calendar is the one named like the
// login of their Home Assistant user, else like the person, case and spaces
// aside; without one the calendar is empty.
func TestReachablePeopleWithTheirOwnCalendar(t *testing.T) {
	persons := map[string]config.Person{
		"stefan_rinke": {Name: "Stefan Rinke", Entity: "person.stefan_rinke", AloneIsMe: true},
		"ben":          {Name: "Ben", Entity: "person.ben", Channels: []string{"notify.ben_phone"}},
		"anna":         {Name: "Anna", Entity: "person.anna", AloneIsMe: true},
		"gast":         {Name: "Gast", Entity: "person.gast"}, // no channel: a message would not reach them
	}
	logins := map[string]string{"person.stefan_rinke": "stefan", "person.anna": "anna.m"}
	cals := []ownable{{Name: "Stefan"}, {Name: "ben "}, {Name: "Familie"}, {Name: ""}}
	got, _ := reachablePeople(persons, logins, cals, nil)
	want := []struct{ key, login, cal string }{{"anna", "anna.m", ""}, {"ben", "", "ben "}, {"stefan_rinke", "stefan", "Stefan"}}
	if len(got) != len(want) {
		t.Fatalf("people: %+v", got)
	}
	for i, w := range want {
		if got[i].Key != w.key || got[i].Login != w.login || strings.Join(got[i].Calendars, ", ") != w.cal {
			t.Errorf("person %d: %+v, want %s with calendar %q", i, got[i], w.key, w.cal)
		}
	}
}

// A first name alone is no claim: "Stefan Rinke" without a login "stefan"
// does not own the calendar "Stefan".
func TestNoCalendarByFirstName(t *testing.T) {
	got, _ := reachablePeople(map[string]config.Person{
		"stefan_rinke": {Name: "Stefan Rinke", Entity: "person.stefan_rinke", AloneIsMe: true},
	}, nil, []ownable{{Name: "Stefan"}}, nil)
	if len(got) != 1 || len(got[0].Calendars) != 0 {
		t.Errorf("matched by first name: %+v", got)
	}
}

// docs/spec/todo-due.md, The briefing: a person's own to-do list by the
// same convention as their calendar.
func TestTD16_ThePersonalBriefingGetsThePersonsList(t *testing.T) {
	persons := map[string]config.Person{
		"anna": {Name: "Anna", Entity: "person.anna", AloneIsMe: true},
		"ben":  {Name: "Ben", Entity: "person.ben", Channels: []string{"notify.ben_phone"}},
	}
	got, _ := reachablePeople(persons, nil, nil, []ownable{{Name: "Anna"}, {Name: "Einkauf"}})
	if len(got) != 2 || !slices.Equal(got[0].Lists, []string{"Anna"}) || len(got[1].Lists) != 0 {
		t.Fatalf("people: %+v", got)
	}
}
