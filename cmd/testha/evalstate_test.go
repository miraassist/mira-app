package main

import "testing"

// entity_state with a volume (docs/spec/evals.md): the volume in percent,
// with or without a state.
func TestEntityStateChecksTheVolume(t *testing.T) {
	at := func(state string, volume *float64) entityState {
		st := entityState{State: state}
		st.Attributes.Volume = volume
		return st
	}
	level, forty := 0.4, 40.0
	for name, c := range map[string]struct {
		st   entityState
		want StateCheck
		ok   bool
	}{
		"the volume":              {at("idle", &level), StateCheck{Volume: &forty}, true},
		"another volume":          {at("idle", new(float64)), StateCheck{Volume: &forty}, false},
		"no volume":               {at("off", nil), StateCheck{Volume: &forty}, false},
		"the volume, wrong state": {at("idle", &level), StateCheck{State: "playing", Volume: &forty}, false},
		"a state alone":           {at("open", nil), StateCheck{State: "opening|open"}, true},
		"a wrong state alone":     {at("closed", nil), StateCheck{State: "opening|open"}, false},
	} {
		if got := findState(c.st, c.want); (got == "") != c.ok {
			t.Errorf("%s: %q", name, got)
		}
	}
}
