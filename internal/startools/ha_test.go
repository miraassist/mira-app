package startools_test

import (
	"context"
	"encoding/json"
	"errors"
	"strings"
	"testing"

	"github.com/miraassist/mira-app/internal/startools"
)

// fakeHA is Home Assistant for ha.entities and ha.state: entities by
// integration, states by entity id; an entity in failing cannot be read.
type fakeHA struct {
	entities map[string][]startools.HAEntity
	states   map[string]string
	failing  map[string]error
	read     []string
}

func (f *fakeHA) Entities(integration string) []startools.HAEntity { return f.entities[integration] }

func (f *fakeHA) Entity(id string) (string, bool) {
	for in, list := range f.entities {
		for _, e := range list {
			if e.EntityID == id {
				return in, e.Exposed
			}
		}
	}
	return "", false
}

func (f *fakeHA) State(_ context.Context, id string) (json.RawMessage, error) {
	f.read = append(f.read, id)
	if err := f.failing[id]; err != nil {
		return nil, err
	}
	return json.RawMessage(f.states[id]), nil
}

func offersHA() *fakeHA {
	return &fakeHA{
		entities: map[string][]startools.HAEntity{
			"lidl": {{EntityID: "sensor.lidl_coupons", UniqueID: "lidl_DE_coupons", Name: "Lidl Coupons"},
				{EntityID: "sensor.lidl_offers", UniqueID: "lidl_DE1", Name: "Lidl Offers", Exposed: true},
				{EntityID: "sensor.lidl_offers_preview", UniqueID: "lidl_DE1_preview", Name: "Lidl Offers Preview", Exposed: true}},
			"aldi": {{EntityID: "sensor.aldi_sud_offers", UniqueID: "aldi_sued_sued_current", Name: "ALDI SÜD Offers", Exposed: true}},
		},
		states: map[string]string{
			"sensor.lidl_offers":  `{"entity_id":"sensor.lidl_offers","state":"1","attributes":{"discounts":[{"title":"Lavazza","price":"9.89 €"}],"friendly_name":"Lidl Offers"}}`,
			"sensor.lidl_coupons": `{"entity_id":"sensor.lidl_coupons","state":"1","attributes":{"coupons":["Kaffee"]}}`,
		},
		failing: map[string]error{"sensor.lidl_offers_preview": errors.New("home assistant: 404 Not Found")},
	}
}

const haSrc = `
def liste(integration):
    """Listet.

    Args:
      integration (str): Die Integration.
    """
    return [{"id": e.entity_id, "unique": e.unique_id, "name": e.name} for e in ha.entities(integration)]

def lies(entity):
    """Liest.

    Args:
      entity (str): Die Entität.
    """
    s = ha.state(entity)
    return {"ok": s.ok, "state": s.state, "titel": [d["title"] for d in s.attributes.get("discounts", [])], "error": s.error}
`

// SL-31 ha.entities lists the entities of an integration the skill names
func TestSL31_HAEntitiesListsTheEntitiesOfAnIntegrationTheSkillNames(t *testing.T) {
	f, logs := load(t, haSrc)
	h := offersHA()
	// Given a skill whose tools.integrations names lidl
	env := startools.Env{HA: h, Integrations: []string{"lidl"}}
	// When its tool calls ha.entities("lidl")
	res := f.Call(context.Background(), "liste", []byte(`{"integration":"lidl"}`), env)
	// Then it gets the entities of the integration lidl with entity id, unique id and name
	want := `[{"id":"sensor.lidl_offers","name":"Lidl Offers","unique":"lidl_DE1"},{"id":"sensor.lidl_offers_preview","name":"Lidl Offers Preview","unique":"lidl_DE1_preview"}]`
	if res.Err != nil || res.Text != want {
		t.Errorf("liste lidl: %s %v", res.Text, res.Err)
	}
	if len(h.read) != 0 {
		t.Errorf("ha.entities called Home Assistant: %v", h.read)
	}
	// And ha.entities("aldi") fails naming aldi and tools.integrations
	res = f.Call(context.Background(), "liste", []byte(`{"integration":"aldi"}`), env)
	if res.Err == nil || !strings.Contains(res.Err.Error(), "may not read the integration aldi") ||
		!strings.Contains(res.Err.Error(), "tools.integrations") {
		t.Errorf("liste aldi: %v", res.Err)
	}
	if !strings.Contains(logs.String(), "reading an integration refused") {
		t.Errorf("no log line of the refusal:\n%s", logs)
	}
	// Without Home Assistant the module says so.
	res = f.Call(context.Background(), "liste", []byte(`{"integration":"lidl"}`), startools.Env{Integrations: []string{"lidl"}})
	if res.Err == nil || !strings.Contains(res.Err.Error(), "Home Assistant cannot be read here") {
		t.Errorf("without HA: %v", res.Err)
	}
}

// SL-32 ha.state reads an entity with its attributes
func TestSL32_HAStateReadsAnEntityWithItsAttributes(t *testing.T) {
	f, logs := load(t, haSrc)
	h := offersHA()
	// Given a skill whose tools.integrations names lidl
	env := startools.Env{HA: h, Integrations: []string{"lidl"}}
	// When its tool calls ha.state for an entity of lidl
	res := f.Call(context.Background(), "lies", []byte(`{"entity":"sensor.lidl_offers"}`), env)
	// Then it gets ok, the state and the attributes as a dictionary
	if res.Err != nil || res.Text != `{"error":"","ok":true,"state":"1","titel":["Lavazza"]}` {
		t.Errorf("lies: %s %v", res.Text, res.Err)
	}
	// and the page sees the read as an event
	if len(res.Events) != 1 || res.Events[0].Kind != "ha" || res.Events[0].Entity != "sensor.lidl_offers" ||
		!strings.Contains(res.Events[0].Start, "Lavazza") {
		t.Errorf("events %+v", res.Events)
	}
	// And ha.state for an entity of another integration fails naming the entity and its integration
	res = f.Call(context.Background(), "lies", []byte(`{"entity":"sensor.aldi_sud_offers"}`), env)
	if res.Err == nil || !strings.Contains(res.Err.Error(), "may not read sensor.aldi_sud_offers (aldi)") {
		t.Errorf("aldi: %v", res.Err)
	}
	res = f.Call(context.Background(), "lies", []byte(`{"entity":"sensor.weg"}`), env)
	if res.Err == nil || !strings.Contains(res.Err.Error(), "sensor.weg (no integration Mira knows)") {
		t.Errorf("unknown: %v", res.Err)
	}
	if strings.Contains(strings.Join(h.read, " "), "aldi") || strings.Contains(strings.Join(h.read, " "), "weg") {
		t.Errorf("a refused entity was read: %v", h.read)
	}
	// And ha.state for an entity Home Assistant cannot read gives ok False with the error and leaves a log line
	res = f.Call(context.Background(), "lies", []byte(`{"entity":"sensor.lidl_offers_preview"}`), env)
	if res.Err != nil || res.Text != `{"error":"home assistant: 404 Not Found","ok":false,"state":"","titel":[]}` {
		t.Errorf("failing: %s %v", res.Text, res.Err)
	}
	if !strings.Contains(logs.String(), "could not read an entity") || !strings.Contains(logs.String(), "sensor.lidl_offers_preview") {
		t.Errorf("no log line of the failed read:\n%s", logs)
	}
	// Attributes that nest too deep are not decoded: ok False, with the reason.
	h.states["sensor.lidl_offers"] = `{"state":"1","attributes":{"x":` + strings.Repeat("[", 1500) + strings.Repeat("]", 1500) + `}}`
	res = f.Call(context.Background(), "lies", []byte(`{"entity":"sensor.lidl_offers"}`), env)
	if res.Err != nil || !strings.Contains(res.Text, "nests deeper than 1000 levels") {
		t.Errorf("deep: %s %v", res.Text, res.Err)
	}
}

// SL-34 ha sees only entities exposed to Assist
func TestSL34_HASeesOnlyEntitiesExposedToAssist(t *testing.T) {
	f, logs := load(t, haSrc)
	h := offersHA()
	// Given a skill whose tools.integrations names lidl, and an entity of lidl not exposed to Assist
	env := startools.Env{HA: h, Integrations: []string{"lidl"}}
	// When its tool calls ha.entities("lidl")
	res := f.Call(context.Background(), "liste", []byte(`{"integration":"lidl"}`), env)
	// Then the entity is not in the list
	if res.Err != nil || strings.Contains(res.Text, "coupons") || !strings.Contains(res.Text, "sensor.lidl_offers") {
		t.Errorf("liste: %s %v", res.Text, res.Err)
	}
	// And ha.state for it fails naming the entity and the exposure to Assist, without reading it
	res = f.Call(context.Background(), "lies", []byte(`{"entity":"sensor.lidl_coupons"}`), env)
	if res.Err == nil || !strings.Contains(res.Err.Error(), "may not read sensor.lidl_coupons: it is not exposed to Assist") {
		t.Errorf("coupons: %v", res.Err)
	}
	if len(h.read) != 0 {
		t.Errorf("a refused entity was read: %v", h.read)
	}
	if !strings.Contains(logs.String(), "not exposed to Assist") {
		t.Errorf("no log line of the refusal:\n%s", logs)
	}
}
