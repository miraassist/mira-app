package routines

import (
	"encoding/json"
	"strings"
	"testing"
)

// RO-08 (the task an offer brings): the hall light on after motion in the
// hall, in the dark, on workdays, while Stefan is home; the shutters after
// sunset on weekends; what cannot be written is an error naming it.
func TestRO08_TheTaskOfARoutine(t *testing.T) {
	h := House{Workday: "binary_sensor.workday_sensor", Persons: map[string]string{"stefan": "person.stefan"}}
	cfg, err := Task("light.flur", "on", "Flurlicht", Draft{
		Trigger:    Trigger{Kind: "event", Event: "binary_sensor.bewegung_flur → on"},
		Conditions: []string{"sun below horizon", "stefan home"}, Days: "workdays",
		Wording: "Du machst das Flurlicht an, wenn du heimkommst."}, h)
	if err != nil {
		t.Fatal(err)
	}
	b, _ := json.Marshal(cfg)
	for _, want := range []string{
		`"triggers":[{"entity_id":"binary_sensor.bewegung_flur","to":"on","trigger":"state"}]`,
		`{"condition":"state","entity_id":"sun.sun","state":"below_horizon"}`,
		`{"condition":"state","entity_id":"person.stefan","state":"home"}`,
		`{"condition":"state","entity_id":"binary_sensor.workday_sensor","state":"on"}`,
		`"actions":[{"action":"light.turn_on","target":{"entity_id":"light.flur"}}]`,
		`"alias":"Flurlicht"`, `"description":"Du machst das Flurlicht an, wenn du heimkommst."`,
	} {
		if !strings.Contains(string(b), want) {
			t.Errorf("missing %s in %s", want, b)
		}
	}

	cfg, err = Task("cover.wohnzimmer", "closed", "Rollladen", Draft{
		Trigger: Trigger{Kind: "sun", Sun: "sunset", Offset: 62}, Days: "sat,sun"}, House{})
	if err != nil {
		t.Fatal(err)
	}
	b, _ = json.Marshal(cfg)
	for _, want := range []string{`{"event":"sunset","offset":"+01:02:00","trigger":"sun"}`,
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
		"a lock":             {"lock.haustuer", "locked", Draft{Trigger: Trigger{Kind: "time", Time: "22:30"}}, `"locked" on lock.haustuer`},
		"workday, no sensor": {"light.flur", "on", Draft{Trigger: Trigger{Kind: "time", Time: "22:30"}, Conditions: []string{"workday"}}, `"workday"`},
	} {
		if _, err := Task(c.entity, c.action, "x", c.d, House{}); err == nil || !strings.Contains(err.Error(), c.want) {
			t.Errorf("%s: %v", name, err)
		}
	}
	if a, err := Switching("cover.kueche", "position 40"); err != nil || a["data"].(map[string]any)["position"] != 40 {
		t.Errorf("position: %v %v", a, err)
	}
}
