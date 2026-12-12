package routines

import (
	"encoding/json"
	"strings"
	"testing"
)

// RO-10 (the task a yes saves): the hall light on after the front door, in
// the dark, on workdays, asked at Stefan's satellite; the shutters after
// sunset in the living room; what cannot be written is an error naming it.
func TestRO10_TheAskingTaskOfAYes(t *testing.T) {
	h := House{Workday: "binary_sensor.workday_sensor", Persons: map[string]string{"stefan": "person.stefan"}}
	cfg, err := AskingTask("light.flur", "on", "stefan", "flur", Draft{
		Trigger:    Trigger{Kind: "event", Event: "binary_sensor.haustuer → on"},
		Conditions: []string{"sun below horizon", "stefan home"}, Days: "workdays",
		Wording: "Du machst das Flurlicht an, wenn du heimkommst.", Question: "Soll ich das Flurlicht einschalten?"}, h)
	if err != nil {
		t.Fatal(err)
	}
	b, _ := json.Marshal(cfg)
	for _, want := range []string{
		`"triggers":[{"entity_id":"binary_sensor.haustuer","to":"on","trigger":"state"}]`,
		`{"condition":"state","entity_id":"sun.sun","state":"below_horizon"}`,
		`{"condition":"state","entity_id":"person.stefan","state":"home"}`,
		`{"condition":"state","entity_id":"binary_sensor.workday_sensor","state":"on"}`,
		`"action":"mira.ask"`, `"person":"stefan"`, `"question":"Soll ich das Flurlicht einschalten?"`,
		`"actions":[{"action":"light.turn_on","target":{"entity_id":"light.flur"}}]`,
	} {
		if !strings.Contains(string(b), want) {
			t.Errorf("missing %s in %s", want, b)
		}
	}

	cfg, err = AskingTask("cover.wohnzimmer", "closed", "", "wohnzimmer", Draft{
		Trigger: Trigger{Kind: "sun", Sun: "sunset", Offset: 62}, Days: "sat,sun", Question: "Rollläden runter?"}, House{})
	if err != nil {
		t.Fatal(err)
	}
	b, _ = json.Marshal(cfg)
	for _, want := range []string{`{"event":"sunset","offset":"+01:02:00","trigger":"sun"}`, `"area":"wohnzimmer"`,
		`"weekday":["sat","sun"]`, `"action":"cover.close_cover"`} {
		if !strings.Contains(string(b), want) {
			t.Errorf("missing %s in %s", want, b)
		}
	}

	for name, c := range map[string]struct {
		entity, action string
		d              Draft
		want           string
	}{
		"a person unknown":   {"light.flur", "on", Draft{Trigger: Trigger{Kind: "time", Time: "22:30"}, Conditions: []string{"ben home"}}, `"ben home"`},
		"a switching":        {"media_player.tv", "playing", Draft{Trigger: Trigger{Kind: "time", Time: "22:30"}}, `"playing" on media_player.tv`},
		"workday, no sensor": {"light.flur", "on", Draft{Trigger: Trigger{Kind: "time", Time: "22:30"}, Conditions: []string{"workday"}}, `"workday"`},
	} {
		if _, err := AskingTask(c.entity, c.action, "anna", "", c.d, House{}); err == nil || !strings.Contains(err.Error(), c.want) {
			t.Errorf("%s: %v", name, err)
		}
	}
	if _, err := AskingTask("light.flur", "on", "", "", Draft{Trigger: Trigger{Kind: "time", Time: "22:30"}}, House{}); err == nil {
		t.Error("an asking task without a place to ask")
	}
	if a, err := YesAction("cover.kueche", "position 40"); err != nil || a["data"].(map[string]any)["position"] != 40 {
		t.Errorf("position: %v %v", a, err)
	}
}
