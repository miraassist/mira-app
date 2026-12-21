package calendar

import (
	"context"
	"slices"
	"strings"
	"testing"
)

// ownSetup is the household of docs/spec/personal-calendars.feature: Anna
// has chosen "Anna privat", "Anna Arbeit" and "Anna & Ben", Ben only
// "Anna & Ben"; "Familie" is nobody's.
func ownSetup(t *testing.T) (*Calendar, *[]acted) {
	t.Helper()
	c, calls, _, _ := createSetup(t,
		Info{Entity: "calendar.anna_privat", Name: "Anna privat", Writable: true},
		Info{Entity: "calendar.anna_arbeit", Name: "Anna Arbeit", Writable: true},
		Info{Entity: "calendar.anna_ben", Name: "Anna & Ben", Writable: true},
		Info{Entity: "calendar.familie", Name: "Familie", Writable: true})
	chosen := map[string][]string{
		"anna": {"calendar.anna_privat", "calendar.anna_arbeit", "calendar.anna_ben"},
		"ben":  {"calendar.anna_ben"},
	}
	c.opts.Owners = func(_ context.Context, cal Info) []string {
		var out []string
		for _, p := range []string{"anna", "ben"} {
			if slices.Contains(chosen[p], cal.Entity) {
				out = append(out, p)
			}
		}
		return out
	}
	return c, calls
}

// OK-03 A calendar chosen by two persons is the own calendar of both
func TestOK03_ACalendarChosenByTwoIsOwnOfBoth(t *testing.T) {
	c, calls := ownSetup(t)
	if out := create(t, c, "ben", `{"title":"Kino","day":"2026-12-05","calendar":"Anna & Ben"}`); out != "" {
		t.Fatalf("Ben may not write to the shared calendar: %s", out)
	}
	if len(*calls) != 1 || (*calls)[0].data["entity_id"] != "calendar.anna_ben" {
		t.Fatalf("calls = %+v", *calls)
	}
	// Ben has only the one own calendar: taken without asking.
	if out := create(t, c, "ben", `{"title":"Sport","day":"2026-12-06"}`); out != "" {
		t.Fatal(out)
	}
	if (*calls)[1].data["entity_id"] != "calendar.anna_ben" {
		t.Fatalf("calls = %+v", *calls)
	}
	// For a third person it is another person's.
	if out := create(t, c, "elke", `{"title":"X","day":"2026-12-05","calendar":"Anna & Ben"}`); out == "" {
		t.Fatal("a third person wrote to Anna's and Ben's calendar")
	}
	if len(*calls) != 2 {
		t.Fatalf("calls = %+v", *calls)
	}
}

// OK-04 Several own calendars and none named: Mira asks among them
func TestOK04_SeveralOwnCalendarsAsk(t *testing.T) {
	c, calls := ownSetup(t)
	for _, args := range []string{`{"title":"Zahnarzt","start":"2026-12-03 10:00"}`,
		`{"title":"Zahnarzt","start":"2026-12-03 10:00","calendar":"default"}`} {
		out := create(t, c, "anna", args)
		if out == "" {
			t.Fatalf("%s: entered without asking", args)
		}
		for _, name := range []string{"Anna privat", "Anna Arbeit", "Anna & Ben"} {
			if !strings.Contains(out, name) {
				t.Errorf("%s: the question does not name %q: %s", args, name, out)
			}
		}
		if strings.Contains(out, "Familie") {
			t.Errorf("%s: the question names a calendar that is not hers: %s", args, out)
		}
	}
	if len(*calls) != 0 {
		t.Fatalf("calls = %+v", *calls)
	}
	// The check of a skill's field asks the same way.
	ctx := context.Background()
	if _, err := c.calendarFor(ctx, NewEvent{Person: "anna", Calendar: "default"}); err == nil || !strings.Contains(err.Error(), "Anna Arbeit") {
		t.Fatalf("err = %v", err)
	}
}

// OK-05 The memory's default is taken without asking
func TestOK05_TheMemorysDefaultIsTaken(t *testing.T) {
	c, calls := ownSetup(t)
	if out := create(t, c, "anna", `{"title":"Yoga","day":"2026-12-05","calendar":"Anna privat"}`); out != "" {
		t.Fatal(out)
	}
	if len(*calls) != 1 || (*calls)[0].data["entity_id"] != "calendar.anna_privat" {
		t.Fatalf("calls = %+v", *calls)
	}
}

// OK-06 Another person's chosen calendar is refused
func TestOK06_AnotherPersonsChosenCalendarIsRefused(t *testing.T) {
	c, calls := ownSetup(t)
	out := create(t, c, "ben", `{"title":"Meeting","start":"2026-12-07 09:00","calendar":"Anna Arbeit"}`)
	if out == "" || len(*calls) != 0 {
		t.Fatalf("entered: %q %+v", out, *calls)
	}
	for _, name := range []string{"Anna & Ben", "Familie"} {
		if !strings.Contains(out, name) {
			t.Errorf("the answer does not name %q: %s", name, out)
		}
	}
	if strings.Contains(out, "Möglich: Anna privat") || strings.Contains(out, ", Anna privat") {
		t.Errorf("the answer offers Anna's own: %s", out)
	}
}
