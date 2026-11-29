package characters

import (
	"strings"
	"testing"

	"github.com/miraassist/mira-app/internal/config"
	"github.com/miraassist/mira-app/internal/ha/structure"
	haws "github.com/miraassist/mira-app/internal/ha/ws"
	"github.com/miraassist/mira-app/internal/i18n"
)

// docs/spec/characters.md, step 4.

// house has the living room's satellite (sat-wz), the kitchen's (sat-k) and
// one in the bathroom (sat-bad), each with its select "Assistant" and a
// second one; Mira's agent and Billy's.
func house() structure.Snapshot {
	sat := func(id, area string) []haws.Entity {
		return []haws.Entity{
			{EntityID: "assist_satellite." + id, DeviceID: id},
			{EntityID: "select." + id + "_assistant", DeviceID: id, TranslationKey: "pipeline", EntityCat: "config"},
			{EntityID: "select." + id + "_assistant_2", DeviceID: id, TranslationKey: "pipeline_n", EntityCat: "config"},
		}
	}
	var entities []haws.Entity
	for _, s := range [][2]string{{"sat-wz", "wohnzimmer"}, {"sat-k", "kueche"}, {"sat-bad", "bad"}} {
		entities = append(entities, sat(s[0], s[1])...)
	}
	entities = append(entities,
		haws.Entity{EntityID: "conversation.mira", Platform: "mira", UniqueID: "entry1"},
		haws.Entity{EntityID: "conversation.billy", Platform: "mira", UniqueID: "entry1:character:billy"},
		haws.Entity{EntityID: "conversation.google", Platform: "google_generative_ai_conversation", UniqueID: "g"},
	)
	return structure.Build(structure.Registry{
		Areas: []haws.Area{{AreaID: "wohnzimmer", Name: "Wohnzimmer"}, {AreaID: "kueche", Name: "Küche"}, {AreaID: "bad", Name: "Bad"}},
		Devices: []haws.Device{{ID: "sat-wz", AreaID: "wohnzimmer"}, {ID: "sat-k", AreaID: "kueche"}, {ID: "sat-bad", AreaID: "bad"},
			{ID: "pipeline-less"}},
		Entities: entities,
	})
}

var pipelineList = []byte(`{"pipelines":[
  {"id":"p1","name":"Mira","conversation_engine":"conversation.mira"},
  {"id":"p2","name":"Billy","conversation_engine":"conversation.billy"},
  {"id":"p3","name":"Gemini","conversation_engine":"conversation.google"},
  {"id":"p4","name":"Alt","conversation_engine":"entry1"}],
  "preferred_pipeline":"p1"}`)

// CR-11 Where a character stands comes from the satellite's pipeline
func TestCR11_WhereACharacterStandsComesFromTheSatellitesPipeline(t *testing.T) {
	snap := house()
	selects := Selects(snap)
	if len(selects) != 3 || selects["select.sat-wz_assistant"] != "sat-wz" {
		t.Fatalf("selects %v", selects)
	}
	pipelines, preferred, err := Pipelines(pipelineList)
	if err != nil || preferred != "p1" || len(pipelines) != 4 {
		t.Fatalf("%v %q %v", pipelines, preferred, err)
	}
	states := map[string]string{"select.sat-wz_assistant": "Billy", "select.sat-k_assistant": "preferred",
		"select.sat-bad_assistant": "Gemini"}
	places, problems := Places(selects, states, pipelines, preferred, Agents(snap))
	if len(places) != 2 || places["sat-wz"] != "billy" || places["sat-k"] != Mira || len(problems) != 0 {
		t.Errorf("places %v, problems %v", places, problems)
	}
	// Mira's agent by her entry's id, and a select that names no pipeline
	states["select.sat-bad_assistant"], states["select.sat-k_assistant"] = "Alt", "Weg"
	places, problems = Places(selects, states, pipelines, preferred, Agents(snap))
	if places["sat-bad"] != Mira || len(problems) != 1 || !strings.Contains(problems[0], `select.sat-k_assistant names "Weg"`) {
		t.Errorf("places %v, problems %v", places, problems)
	}
	if _, _, err := Pipelines([]byte(`{"pipelines":"nein"}`)); err == nil || !strings.Contains(err.Error(), "nein") {
		t.Errorf("a list that does not parse: %v", err)
	}
}

// CR-24 A new character starts with its template and a paragraph on the others
func TestCR24_ANewCharacterStartsWithItsTemplateAndAParagraphOnTheOthers(t *testing.T) {
	snap := house()
	chars := []config.Character{{ID: "martha", Name: "Martha"}}
	places := map[string]string{"sat-k": Mira, "sat-bad": Mira}
	got, err := StartText(i18n.DE, "Billy", "kumpel", chars, places, snap)
	if err != nil {
		t.Fatal(err)
	}
	if !strings.HasPrefix(got, "Du bist Billy, der Kumpel im Haus.") ||
		!strings.Contains(got, "\n\nAußer dir gibt es noch Mira (Bad, Küche) und Martha (an keinem Satelliten). Ihr kümmert euch") ||
		!strings.HasSuffix(got, "auch Antworten, die ein anderer gegeben hat.") {
		t.Errorf("start:\n%s", got)
	}
	if _, err := StartText(i18n.DE, "Billy", "pirat", chars, places, snap); err == nil {
		t.Error("an unknown template")
	}
}

// CR-25 Without others or without a template
func TestCR25_WithoutOthersOrWithoutATemplate(t *testing.T) {
	got, err := StartText(i18n.EN, "Billy", "", nil, nil, house())
	if err != nil || got != "Besides you there are Mira (at no satellite). You look after this house and its people together. What one of you said or remembered, you all know, answers another one gave too." {
		t.Errorf("%q %v", got, err)
	}
	// The character itself is not among the others.
	if got, _ := StartText(i18n.DE, "Billy", "", []config.Character{{ID: "billy", Name: "Billy"}}, nil, house()); strings.Contains(got, "Billy") {
		t.Errorf("names itself: %s", got)
	}
}
