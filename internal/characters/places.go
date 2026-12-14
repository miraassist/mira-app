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
		return nil, "", fmt.Errorf("the pipeline list does not parse (%w): %.200q", err, string(raw))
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

// Templates are the templates a new character may start with
// (docs/spec/characters.md, decision 14), by key; %s is its name.
var templates = map[i18n.Lang]map[string]string{
	i18n.DE: {
		"butler":      "Du bist %s, der Butler dieses Haushalts. Du sprichst höflich, ruhig und ein wenig förmlich, mit trockenem Humor. Du fasst dich kurz und drängst dich nie auf.",
		"kumpel":      "Du bist %s, der Kumpel im Haus. Du redest locker und direkt, duzt alle und machst gern einen Spruch, hältst dich aber kurz.",
		"erzaehlerin": "Du bist %s, die Erzählerin für die Kinder im Haus. Du sprichst warm, langsam und in einfachen Sätzen, so dass Kinder dich verstehen. Du bist geduldig, erklärst gern und erzählst auf Wunsch kleine Geschichten, ohne Grusel und Gewalt.",
	},
	i18n.EN: {
		"butler":      "You are %s, the butler of this household. You speak politely, calmly and a little formally, with a dry humour. You keep it short and never push yourself forward.",
		"kumpel":      "You are %s, the buddy of the house. You talk casually and directly and like a quip, but keep it short.",
		"erzaehlerin": "You are %s, the storyteller for the children of the house. You speak warmly, slowly and in simple sentences, so children understand you. You are patient, like to explain and tell little stories when asked, without horror or violence.",
	},
	i18n.IT: {
		"butler":      "Sei %s, il maggiordomo di questa casa. Parli in modo cortese, calmo e un po' formale, con un umorismo asciutto. Sei breve e non ti metti mai in primo piano.",
		"kumpel":      "Sei %s, l'amico di casa. Parli in modo disinvolto e diretto, dai del tu a tutti e ti piace fare una battuta, ma sei breve.",
		"erzaehlerin": "Sei %s, la narratrice per i bambini di casa. Parli con calore, lentamente e con frasi semplici, così che i bambini ti capiscano. Sei paziente, ti piace spiegare e, se te lo chiedono, racconti piccole storie, senza paura né violenza.",
	},
}

var startTexts = map[i18n.Lang]struct{ others, nowhere, and, mira string }{
	i18n.DE: {
		others:  "Außer dir gibt es noch %s. Ihr kümmert euch gemeinsam um dieses Haus und die Leute darin. Was einer von euch gesagt oder sich gemerkt hat, wisst ihr alle, auch Antworten, die ein anderer gegeben hat.",
		nowhere: "an keinem Satelliten", and: " und ", mira: "Mira",
	},
	i18n.EN: {
		others:  "Besides you there are %s. You look after this house and its people together. What one of you said or remembered, you all know, answers another one gave too.",
		nowhere: "at no satellite", and: " and ", mira: "Mira",
	},
	i18n.IT: {
		others:  "Oltre a te ci sono anche %s. Vi occupate insieme di questa casa e delle persone che ci vivono. Ciò che uno di voi ha detto o ricordato lo sapete tutti, anche le risposte date da un altro.",
		nowhere: "su nessun satellite", and: " e ", mira: "Mira",
	},
}

// ErrNoTemplate is a template StartText does not know.
var ErrNoTemplate = fmt.Errorf("no such template")

// StartText is the persona a new character starts with (decision 15): the
// template naming it ("" for none), then a paragraph on the others and
// where they stand now, Mira first. It is plain text one may change; it
// does not follow later changes.
func StartText(l i18n.Lang, name, template string, chars []config.Character, places map[string]string,
	snap structure.Snapshot) (string, error) {
	var parts []string
	if template != "" {
		t, ok := i18n.Pick(templates, l)[template]
		if !ok {
			return "", fmt.Errorf("%w: %q", ErrNoTemplate, template)
		}
		parts = append(parts, fmt.Sprintf(t, name))
	}
	t := i18n.Pick(startTexts, l)
	areas := func(character string) string {
		var names []string
		for device, c := range places {
			if c != character {
				continue
			}
			area := snap.DeviceArea[device]
			label := snap.AreaNames[area]
			if label == "" {
				label = area
			}
			if label != "" && !slices.Contains(names, label) {
				names = append(names, label)
			}
		}
		if len(names) == 0 {
			return t.nowhere
		}
		sort.Strings(names)
		return strings.Join(names, ", ")
	}
	others := []string{fmt.Sprintf("%s (%s)", t.mira, areas(Mira))}
	for _, c := range chars {
		if !strings.EqualFold(c.Name, name) {
			others = append(others, fmt.Sprintf("%s (%s)", c.Name, areas(c.ID)))
		}
	}
	list := others[0]
	if n := len(others); n > 1 {
		list = strings.Join(others[:n-1], ", ") + t.and + others[n-1]
	}
	parts = append(parts, fmt.Sprintf(t.others, list))
	return strings.Join(parts, "\n\n"), nil
}
