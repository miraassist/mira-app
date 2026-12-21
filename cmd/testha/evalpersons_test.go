package main

import (
	"reflect"
	"strings"
	"testing"
)

// setup.persons goes over the kept settings for this scenario only: the
// person's other settings stay, the kept settings are not changed, and an
// unknown person fails (docs/spec/evals.md, A person's own calendars).
func TestWithPersonsPutsTheOwnCalendarsOverTheKeptSettings(t *testing.T) {
	kept := map[string]any{
		"exposed": []string{"calendar.anna"},
		"persons": map[string]any{
			"anna": map[string]any{"entity": "person.anna", "alone_is_me": true, "calendars": []string{"calendar.alt"}},
			"ben":  map[string]any{"entity": "person.ben"},
		},
	}
	got, err := withPersons(kept, map[string]SetupPerson{"anna": {Calendars: []string{"calendar.anna", "calendar.anna_arbeit"}}})
	if err != nil {
		t.Fatal(err)
	}
	anna := got["persons"].(map[string]any)["anna"].(map[string]any)
	want := map[string]any{"entity": "person.anna", "alone_is_me": true, "calendars": []string{"calendar.anna", "calendar.anna_arbeit"}}
	if !reflect.DeepEqual(anna, want) {
		t.Errorf("anna = %v", anna)
	}
	if !reflect.DeepEqual(got["exposed"], kept["exposed"]) || got["persons"].(map[string]any)["ben"] == nil {
		t.Errorf("the rest changed: %v", got)
	}
	if c := kept["persons"].(map[string]any)["anna"].(map[string]any)["calendars"]; !reflect.DeepEqual(c, []string{"calendar.alt"}) {
		t.Errorf("the kept settings changed: %v", c)
	}
	if _, err := withPersons(kept, map[string]SetupPerson{"elke": {}}); err == nil || !strings.Contains(err.Error(), `"elke"`) {
		t.Errorf("err = %v", err)
	}
}
