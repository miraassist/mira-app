// Package characters knows where Mira's characters stand
// (docs/spec/characters.md, step 4): which character answers at each
// satellite, from the satellite's select "Assistant", Home Assistant's
// pipelines and the integration's conversation agents.
package characters

import (
	"encoding/json"
	"fmt"
	"slices"
	"sort"
	"strings"

	"github.com/miraassist/mira-app/internal/config"
	"github.com/miraassist/mira-app/internal/ha/structure"
	"github.com/miraassist/mira-app/internal/i18n"
)

// Mira stands for Mira herself among the characters' ids of Places.
const Mira = ""

// Pipeline is one of Home Assistant's Assist pipelines as Mira needs it.
type Pipeline struct {
	ID, Name string
	// Agent is its conversation_engine: an entity id or an agent's id.
	Agent string
}

// Pipelines reads the answer of assist_pipeline/pipeline/list: the
// pipelines and the id of the preferred one. A pipeline that does not
// parse is an error, which names the answer's start.
func Pipelines(raw json.RawMessage) ([]Pipeline, string, error) {
	var list struct {
		Pipelines []struct {
			ID                 string `json:"id"`
			Name               string `json:"name"`
			ConversationEngine string `json:"conversation_engine"`
		} `json:"pipelines"`
		Preferred string `json:"preferred_pipeline"`
	}
	if err := json.Unmarshal(raw, &list); err != nil {
		return nil, "", fmt.Errorf("the pipeline list does not parse (%v): %.200q", err, string(raw))
	}
	out := make([]Pipeline, 0, len(list.Pipelines))
	for _, p := range list.Pipelines {
		out = append(out, Pipeline{ID: p.ID, Name: p.Name, Agent: p.ConversationEngine})
	}
	return out, list.Preferred, nil
}

// Selects are the satellites' selects "Assistant" (the first pair, decision
// 7): select entity id → the satellite's device id.
func Selects(snap structure.Snapshot) map[string]string {
	out := map[string]string{}
	for _, device := range snap.SatelliteDevices {
		for _, id := range snap.DeviceEntities[device] {
			if e := snap.Entities[id]; structure.Domain(id) == "select" && e.TranslationKey == "pipeline" {
				out[id] = device
			}
		}
	}
	return out
}

// Agents are the integration's conversation agents: what a pipeline names
// as its agent (the entity id, for Mira also her entry's id) → the
// character's id, Mira for Mira.
func Agents(snap structure.Snapshot) map[string]string {
	out := map[string]string{}
	for id, e := range snap.Entities {
		if structure.Domain(id) != "conversation" || e.Platform != "mira" {
			continue
		}
		unique := string(e.UniqueID)
		if _, character, ok := strings.Cut(unique, ":character:"); ok {
			out[id] = character
			continue
		}
		out[id] = Mira
		if unique != "" {
			out[unique] = Mira
		}
	}
	return out
}

// Places are the satellites whose pipeline's agent is Mira's: device id →
// character id (Mira for Mira). states are the selects' states; a state
// that names no pipeline is in problems, with the select.
func Places(selects map[string]string, states map[string]string, pipelines []Pipeline, preferred string,
	agents map[string]string) (places map[string]string, problems []string) {
	places = map[string]string{}
	byName, byID := map[string]Pipeline{}, map[string]Pipeline{}
	for _, p := range pipelines {
		if _, ok := byName[p.Name]; !ok {
			byName[p.Name] = p
		}
		byID[p.ID] = p
	}
	ids := make([]string, 0, len(selects))
	for id := range selects {
		ids = append(ids, id)
	}
	sort.Strings(ids)
	for _, id := range ids {
		state, ok := states[id]
		if !ok || state == "unavailable" || state == "unknown" {
			continue
		}
		p, found := byName[state]
		if state == "preferred" {
			p, found = byID[preferred]
		}
		if !found {
			problems = append(problems, fmt.Sprintf("%s names %q, which is no pipeline", id, state))
			continue
		}
		if character, ok := agents[p.Agent]; ok {
			places[selects[id]] = character
		}
	}
	return places, problems
}

var sectionTexts = map[i18n.Lang]struct{ head, line, nowhere, mira string }{
	i18n.DE: {
		head:    "## Die anderen Charaktere\nIhr seid alle Mira: dasselbe Haus, dieselben Personen, dasselbe Gedächtnis, nur mit eigenem Namen und eigener Art. Wer an welchem Satelliten antwortet:",
		line:    "- %s: %s",
		nowhere: "an keinem Satelliten",
		mira:    "Mira",
	},
	i18n.EN: {
		head:    "## The other characters\nYou are all Mira: the same house, the same people, the same memory, only with your own name and your own manner. Who answers at which satellite:",
		line:    "- %s: %s",
		nowhere: "at no satellite",
		mira:    "Mira",
	},
}

// Section is what layer 1 of self's prefix says of the other characters
// and their areas (decision 5); "" without characters. self is Mira for
// Mira herself.
func Section(l i18n.Lang, self string, chars []config.Character, places map[string]string, snap structure.Snapshot) string {
	if len(chars) == 0 {
		return ""
	}
	t := i18n.Pick(sectionTexts, l)
	areas := func(character string) string {
		var names []string
		for device, c := range places {
			if c != character {
				continue
			}
			area := snap.DeviceArea[device]
			name := snap.AreaNames[area]
			if name == "" {
				name = area
			}
			if name != "" && !slices.Contains(names, name) {
				names = append(names, name)
			}
		}
		if len(names) == 0 {
			return t.nowhere
		}
		sort.Strings(names)
		return strings.Join(names, ", ")
	}
	lines := []string{t.head}
	if self != Mira {
		lines = append(lines, fmt.Sprintf(t.line, t.mira, areas(Mira)))
	}
	for _, c := range chars {
		if c.ID != self {
			lines = append(lines, fmt.Sprintf(t.line, c.Name, areas(c.ID)))
		}
	}
	return strings.Join(lines, "\n")
}
