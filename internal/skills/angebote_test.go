package skills_test

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/miraassist/mira-app/internal/skills"
	"github.com/miraassist/mira-app/internal/startools"
	"github.com/miraassist/mira-app/internal/tools"
)

// The skill angebote (docs/spec/angebote.md, step 3): its tool suche reads
// the offer sensors of Lidl and Aldi Süd through the module ha.

// offersReader is Home Assistant with the two integrations, on a fixed day:
// Wednesday 16 December 2026 (this week 14 to 20, next week 21 to 27).
type offersReader struct {
	entities map[string][]startools.HAEntity
	states   map[string]string
	failing  map[string]error
	read     []string
}

func (r *offersReader) ReadTool(context.Context, string, json.RawMessage, startools.Turn) (string, bool, error) {
	return "", true, errors.New("angebote reads no tool")
}

func (r *offersReader) Now() time.Time { return time.Date(2026, 12, 16, 10, 0, 0, 0, time.Local) }

func (r *offersReader) Entities(integration string) []startools.HAEntity {
	return r.entities[integration]
}

func (r *offersReader) Entity(id string) (string, bool) {
	for in, list := range r.entities {
		for _, e := range list {
			if e.EntityID == id {
				return in, e.Exposed
			}
		}
	}
	return "", false
}

func (r *offersReader) State(_ context.Context, id string) (json.RawMessage, error) {
	r.read = append(r.read, id)
	if err := r.failing[id]; err != nil {
		return nil, err
	}
	st, ok := r.states[id]
	if !ok {
		return nil, fmt.Errorf("home assistant has no entity %s", id)
	}
	return json.RawMessage(st), nil
}

func sensorState(state string, attrs map[string]any) string {
	b, _ := json.Marshal(map[string]any{"state": state, "attributes": attrs})
	return string(b)
}

func lidlOffer(id, title, brand, price, old, start, end string) map[string]any {
	return map[string]any{"id": id, "title": title, "brand": brand, "category": "Store", "price": price, "old_price": old,
		"discount": "-50%¹⁾", "packaging": "Je 1 kg (Max. 24 Stück)\nNormalpreis: 12.88\n1 kg = 12.88",
		"price_per_unit": "1 kg = 9.89", "start_date": start, "end_date": end}
}

func aldiOffer(product, price, base, category string) map[string]any {
	return map[string]any{"product": product, "price": price, "base_price": base, "category": category}
}

// house is the test house: Lidl's offers and preview of one store, Aldi
// Süd's current and next week, and the sensors the skill must not read
// (coupons, a filter, recipes, Aldi Nord); all exposed to Assist, so the
// skill has to choose by unique id.
func house() *offersReader {
	r := &offersReader{
		entities: map[string][]startools.HAEntity{
			"lidl": {
				{EntityID: "sensor.lidl_maxvorstadt_offers", UniqueID: "lidl_DE1954", Name: "Offers", Exposed: true},
				{EntityID: "sensor.lidl_maxvorstadt_offers_preview", UniqueID: "lidl_DE1954_preview", Name: "Offers Preview", Exposed: true},
				{EntityID: "sensor.lidl_available_coupons", UniqueID: "lidl_DE_available_coupons", Name: "Available Coupons", Exposed: true},
				{EntityID: "sensor.lidl_offer_kaffee", UniqueID: "lidl_DE1954_filter_kaffee", Name: "Offer Kaffee", Exposed: true},
			},
			"aldi": {
				{EntityID: "sensor.aldi_sud_offers", UniqueID: "aldi_sued_both_current", Name: "ALDI SÜD Offers", Exposed: true},
				{EntityID: "sensor.aldi_sud_offers_next", UniqueID: "aldi_sued_both_next", Name: "ALDI SÜD Offers Next", Exposed: true},
				{EntityID: "sensor.aldi_sud_offers_preview", UniqueID: "aldi_sued_both_preview", Name: "ALDI SÜD Offers Preview", Exposed: true},
				{EntityID: "sensor.aldi_sud_recipes", UniqueID: "aldi_sued_both_recipes_current", Name: "Recipes", Exposed: true},
				{EntityID: "sensor.aldi_nord_offers", UniqueID: "aldi_nord_both_current", Name: "ALDI NORD Offers", Exposed: true},
			},
		},
		states: map[string]string{},
	}
	r.states["sensor.lidl_maxvorstadt_offers"] = sensorState("2", map[string]any{"store_name": "Maxvorstadt", "discounts": []any{
		lidlOffer("1", "Lavazza Ganze Bohnen", "LAVAZZA", "9.89 €", "19.99 €", "2026-12-16", "2026-12-19"),
		lidlOffer("2", "Milka I Love Milka", "", "1.39 €", "3.69 €", "2026-12-13", "2026-12-19"),
	}})
	r.states["sensor.lidl_maxvorstadt_offers_preview"] = sensorState("2", map[string]any{"store_name": "Maxvorstadt", "discounts": []any{
		lidlOffer("3", "Jacobs Krönung", "JACOBS", "4.99 €", "6.99 €", "2026-12-21", "2026-12-26"),
		lidlOffer("4", "Danone Actimel", "", "2.99 €", "5.89 €", "2026-12-17", "2026-12-19"),
	}})
	r.states["sensor.aldi_sud_offers"] = sensorState("3", map[string]any{"discounts": []any{
		aldiOffer("NUR NUR NATUR Bio-Speisekartoffeln", "1.69", "Ursprung: Deutschland; 1,5-kg-Netz (orig: 1.99)", "Angebote"),
		aldiOffer("Orangen", "1.99", "Ursprung: Spanien; 2-kg-Netz (orig: 1.99)", "Obst - Zitrusfrüchte"),
		aldiOffer("MOREEN Kaffeepads", "2.29", "36 Stück (orig: 2.79)", "Kaffee - Pads"),
	}})
	r.states["sensor.aldi_sud_offers_next"] = sensorState("2", map[string]any{"discounts": []any{
		aldiOffer("Bananen", "1.29", "1 kg", "Obst - Bananen"),
		aldiOffer("Butter", "1.99", "250 g", "Molkerei"),
	}})
	for _, id := range []string{"sensor.lidl_available_coupons", "sensor.lidl_offer_kaffee", "sensor.aldi_sud_offers_preview",
		"sensor.aldi_sud_recipes", "sensor.aldi_nord_offers"} {
		r.states[id] = sensorState("1", map[string]any{"discounts": []any{aldiOffer("Kaffee Falle", "0.00", "", "Kaffee")}})
	}
	return r
}

type market struct {
	Markt    string              `json:"markt"`
	Gefunden int                 `json:"gefunden"`
	Treffer  []map[string]string `json:"treffer"`
	Hinweis  string              `json:"hinweis"`
}

type offersAnswer struct {
	Woche, Von, Bis, Hinweis string
	Maerkte                  []market
}

func angeboteSuche(t *testing.T, r *offersReader) tools.InternalTool {
	t.Helper()
	loaded, problems := skills.Load([]string{"../../skills"}, map[string]map[string]any{"angebote": {}})
	if len(problems) != 0 || len(loaded) != 1 {
		t.Fatalf("problems %+v", problems)
	}
	if !slices.Equal(loaded[0].Integrations, []string{"lidl", "aldi"}) {
		t.Fatalf("integrations %v", loaded[0].Integrations)
	}
	for _, tl := range skills.StarlarkTools(loaded, connector{on: true}, r, nil) {
		if tl.Name == "angebote__suche" {
			return tl
		}
	}
	t.Fatal("no angebote__suche")
	return tools.InternalTool{}
}

func search(t *testing.T, r *offersReader, args string) (offersAnswer, error) {
	t.Helper()
	out, err := angeboteSuche(t, r).Run(context.Background(), tools.Invocation{Args: json.RawMessage(args)})
	if err != nil {
		return offersAnswer{}, err
	}
	var a offersAnswer
	if err := json.Unmarshal([]byte(out), &a); err != nil {
		t.Fatalf("answer %q: %v", out, err)
	}
	return a, nil
}

func products(m market) []string {
	var out []string
	for _, h := range m.Treffer {
		out = append(out, h["produkt"])
	}
	return out
}

// AN-01 This week's matching offers of both markets
func TestAN01_ThisWeeksMatchingOffersOfBothMarkets(t *testing.T) {
	// Given Lidl's offers and preview and Aldi Süd's current offers in Home Assistant
	r := house()
	// When the tool is asked for "Kaffee" and "Lavazza" this week
	a, err := search(t, r, `{"begriffe":["Kaffee","Lavazza"]}`)
	if err != nil {
		t.Fatal(err)
	}
	// Then it gives per market the offers whose name, brand or category holds a word
	if a.Woche != "diese" || a.Von != "2026-12-14" || a.Bis != "2026-12-20" || len(a.Maerkte) != 2 {
		t.Fatalf("answer %+v", a)
	}
	lidl, aldi := a.Maerkte[0], a.Maerkte[1]
	if lidl.Markt != "Lidl Maxvorstadt" || !slices.Equal(products(lidl), []string{"Lavazza Ganze Bohnen"}) || lidl.Gefunden != 1 {
		t.Errorf("lidl %+v", lidl)
	}
	// with price, the price before and the days
	want := map[string]string{"produkt": "Lavazza Ganze Bohnen", "marke": "LAVAZZA", "preis": "9.89 €", "statt": "19.99 €",
		"normalpreis": "12.88", "rabatt": "-50%", "menge": "Je 1 kg (Max. 24 Stück)", "grundpreis": "1 kg = 9.89",
		"von": "2026-12-16", "bis": "2026-12-19"}
	if len(lidl.Treffer) == 1 && fmt.Sprint(lidl.Treffer[0]) != fmt.Sprint(want) {
		t.Errorf("lidl hit\n%v\nwant\n%v", lidl.Treffer[0], want)
	}
	if aldi.Markt != "Aldi Süd" || !slices.Equal(products(aldi), []string{"MOREEN Kaffeepads"}) {
		t.Errorf("aldi %+v", aldi)
	}
	if h := aldi.Treffer[0]; h["preis"] != "2.29" || h["statt"] != "2.79" || h["menge"] != "36 Stück" || h["kategorie"] != "Kaffee - Pads" {
		t.Errorf("aldi hit %v", h)
	}
	// And it reads only the sensors of this week
	if got := strings.Join(r.read, " "); got != "sensor.lidl_maxvorstadt_offers sensor.lidl_maxvorstadt_offers_preview sensor.aldi_sud_offers" {
		t.Errorf("read %s", got)
	}
}

// AN-02 Next week
func TestAN02_NextWeek(t *testing.T) {
	// Given a Lidl offer starting next Monday and Aldi Süd's sensor of next week
	r := house()
	// When the tool is asked for next week
	a, err := search(t, r, `{"begriffe":["kaffee","jacobs","bananen","milka"],"woche":"naechste"}`)
	if err != nil {
		t.Fatal(err)
	}
	// Then it gives the Lidl offer and the offers of Aldi Süd's next week, and none of this week
	if a.Von != "2026-12-21" || a.Bis != "2026-12-27" || len(a.Maerkte) != 2 {
		t.Fatalf("answer %+v", a)
	}
	if got := products(a.Maerkte[0]); !slices.Equal(got, []string{"Jacobs Krönung"}) {
		t.Errorf("lidl %v", got)
	}
	if got := products(a.Maerkte[1]); !slices.Equal(got, []string{"Bananen"}) {
		t.Errorf("aldi %v", got)
	}
	if strings.Contains(strings.Join(r.read, " "), "sensor.aldi_sud_offers ") || slices.Contains(r.read, "sensor.aldi_sud_offers") {
		t.Errorf("read this week's Aldi sensor: %v", r.read)
	}
}

// AN-03 Aldi has not published next week yet
func TestAN03_AldiHasNotPublishedNextWeekYet(t *testing.T) {
	// Given Aldi Süd's sensor of next week has no offers
	r := house()
	r.states["sensor.aldi_sud_offers_next"] = sensorState("0", map[string]any{"discounts": []any{}})
	// When the tool is asked for next week at Aldi
	a, err := search(t, r, `{"begriffe":["Obst"],"woche":"naechste","markt":"aldi"}`)
	if err != nil {
		t.Fatal(err)
	}
	// Then the answer says that Aldi has published no offers for that week yet
	if len(a.Maerkte) != 1 || a.Maerkte[0].Markt != "Aldi Süd" ||
		!strings.Contains(a.Maerkte[0].Hinweis, "für nächste Woche noch keine Angebote veröffentlicht") {
		t.Errorf("answer %+v", a)
	}
}

// AN-04 Sensors are found by their unique id
func TestAN04_SensorsAreFoundByTheirUniqueID(t *testing.T) {
	// Given the Lidl and Aldi sensors renamed by the user, and the sensors of Aldi Nord, coupons and recipes
	r := house()
	rename := map[string]string{"sensor.lidl_maxvorstadt_offers": "sensor.meine_lidl_angebote", "sensor.aldi_sud_offers": "sensor.aldi_hier"}
	for in, list := range r.entities {
		for i, e := range list {
			if to, ok := rename[e.EntityID]; ok {
				r.entities[in][i].EntityID = to
				r.states[to] = r.states[e.EntityID]
				delete(r.states, e.EntityID)
			}
		}
	}
	// When the tool is asked
	a, err := search(t, r, `{"begriffe":["Kaffee","Falle"]}`)
	if err != nil {
		t.Fatal(err)
	}
	// Then it reads the offer sensors of Lidl and Aldi Süd by their unique id and no other
	if got := strings.Join(r.read, " "); got != "sensor.meine_lidl_angebote sensor.lidl_maxvorstadt_offers_preview sensor.aldi_hier" {
		t.Errorf("read %s", got)
	}
	for _, m := range a.Maerkte {
		if slices.Contains(products(m), "Kaffee Falle") {
			t.Errorf("a sensor that is no offer sensor was read: %+v", m)
		}
	}
}

// AN-05 A market that cannot be read
func TestAN05_AMarketThatCannotBeRead(t *testing.T) {
	// Given Lidl's sensor is unavailable and Aldi Süd's cannot be read from Home Assistant
	r := house()
	r.states["sensor.lidl_maxvorstadt_offers"] = sensorState("unavailable", map[string]any{})
	r.failing = map[string]error{
		"sensor.lidl_maxvorstadt_offers_preview": errors.New("home assistant: 404 Not Found"),
		"sensor.aldi_sud_offers":                 errors.New("home assistant is not reached: connection refused"),
	}
	// When the tool is asked
	a, err := search(t, r, `{"begriffe":["Kaffee"]}`)
	if err != nil {
		t.Fatal(err)
	}
	// Then the answer says per market that it cannot be read, with the reason, and gives no hits for it
	if len(a.Maerkte) != 2 {
		t.Fatalf("answer %+v", a)
	}
	if m := a.Maerkte[0]; m.Hinweis != "nicht lesbar: der Sensor ist unavailable" || len(m.Treffer) != 0 {
		t.Errorf("lidl %+v", m)
	}
	if m := a.Maerkte[1]; m.Hinweis != "nicht lesbar: home assistant is not reached: connection refused" || len(m.Treffer) != 0 {
		t.Errorf("aldi %+v", m)
	}
	// One sensor of Lidl readable is enough for its hits.
	r = house()
	r.failing = map[string]error{"sensor.lidl_maxvorstadt_offers_preview": errors.New("home assistant: 404 Not Found")}
	if a, _ := search(t, r, `{"begriffe":["Lavazza"],"markt":"lidl"}`); len(a.Maerkte) != 1 || a.Maerkte[0].Hinweis != "" ||
		!slices.Equal(products(a.Maerkte[0]), []string{"Lavazza Ganze Bohnen"}) {
		t.Errorf("one of two: %+v", a)
	}
}

// AN-06 Neither integration set up
func TestAN06_NeitherIntegrationSetUp(t *testing.T) {
	// Given Home Assistant has no entity of lidl or aldi
	r := &offersReader{}
	// When the tool is asked
	a, err := search(t, r, `{"begriffe":["Butter"]}`)
	if err != nil {
		t.Fatal(err)
	}
	// Then the answer says that neither integration is set up
	if len(a.Maerkte) != 0 || !strings.Contains(a.Hinweis, "die Integrationen sind nicht eingerichtet oder ihre Angebots-Sensoren nicht für Assist freigegeben") {
		t.Errorf("answer %+v", a)
	}
	// Only one set up: the other market says so.
	r = house()
	delete(r.entities, "aldi")
	if a, _ := search(t, r, `{"begriffe":["Butter"]}`); len(a.Maerkte) != 2 || a.Maerkte[1].Hinweis != "In Home Assistant ist die Integration für Aldi nicht eingerichtet oder ihre Angebots-Sensoren sind nicht für Assist freigegeben" {
		t.Errorf("only lidl: %+v", a)
	}
}

// AN-09 Offer sensors not exposed to Assist
func TestAN09_OfferSensorsNotExposedToAssist(t *testing.T) {
	// Given Lidl's sensors are not exposed to Assist, and Aldi Süd's of this week is but not that of next week
	r := house()
	for i := range r.entities["lidl"] {
		r.entities["lidl"][i].Exposed = false
	}
	for i, e := range r.entities["aldi"] {
		if e.EntityID == "sensor.aldi_sud_offers_next" {
			r.entities["aldi"][i].Exposed = false
		}
	}
	// When the tool is asked for this week and for next week
	a, err := search(t, r, `{"begriffe":["Orangen","Milka"]}`)
	if err != nil {
		t.Fatal(err)
	}
	// Then Lidl says that its integration is not set up or its sensors are not exposed, and Aldi Süd gives this week's hits
	if len(a.Maerkte) != 2 || !strings.Contains(a.Maerkte[0].Hinweis, "nicht für Assist freigegeben") || len(a.Maerkte[0].Treffer) != 0 ||
		!slices.Equal(products(a.Maerkte[1]), []string{"Orangen"}) {
		t.Errorf("this week %+v", a)
	}
	// And for next week Aldi Süd says that the sensor of next week is not exposed
	a, _ = search(t, r, `{"begriffe":["Bananen"],"woche":"naechste","markt":"aldi"}`)
	if len(a.Maerkte) != 1 || a.Maerkte[0].Hinweis != "Bei Aldi Süd ist der Sensor für nächste Woche nicht für Assist freigegeben" {
		t.Errorf("next week %+v", a)
	}
	// And no sensor that is not exposed was read
	for _, id := range r.read {
		if strings.HasPrefix(id, "sensor.lidl") || id == "sensor.aldi_sud_offers_next" {
			t.Errorf("read %s", id)
		}
	}
}

// AN-07 Wrong arguments are the tool's error
func TestAN07_WrongArgumentsAreTheToolsError(t *testing.T) {
	// When the tool is asked without a word, with nine words, for the week "morgen" or the market "rewe"
	for args, want := range map[string]string{
		`{"begriffe":[]}`:    "begriffe ist leer",
		`{"begriffe":[" "]}`: "begriffe ist leer",
		`{"begriffe":["a","b","c","d","e","f","g","h","i"]}`: "begriffe hat 9 Wörter: höchstens 8",
		`{"begriffe":["Kaffee"],"woche":"morgen"}`:           `woche ist "morgen"`,
		`{"begriffe":["Kaffee"],"markt":"rewe"}`:             `markt ist "rewe"`,
	} {
		// Then the tool's error names the value
		r := house()
		if _, err := search(t, r, args); err == nil || !strings.Contains(err.Error(), want) {
			t.Errorf("%s: %v, want %q", args, err, want)
		}
		if len(r.read) != 0 {
			t.Errorf("%s: read %v", args, r.read)
		}
	}
}

// AN-08 At most 15 hits per market, and how many matched
func TestAN08_AtMost15HitsPerMarketAndHowManyMatched(t *testing.T) {
	// Given 20 offers at Lidl that match
	r := house()
	var many []any
	for i := range 20 {
		many = append(many, lidlOffer(fmt.Sprint("k", i), fmt.Sprintf("Kaffee %d", i), "", "1.00 €", "2.00 €", "2026-12-14", "2026-12-20"))
	}
	// and a week of a full brochure besides, so the tool stays within Starlark's steps
	for i := range 300 {
		many = append(many, lidlOffer(fmt.Sprint("x", i), fmt.Sprintf("Artikel %d", i), "MARKE", "1.00 €", "2.00 €", "2026-12-14", "2026-12-20"))
	}
	r.states["sensor.lidl_maxvorstadt_offers"] = sensorState("320", map[string]any{"discounts": many})
	// When the tool is asked
	a, err := search(t, r, `{"begriffe":["kaffee","espresso","bohnen","pads","kapseln","crema","jacobs","tchibo"],"markt":"lidl"}`)
	if err != nil {
		t.Fatal(err)
	}
	// Then it gives 15 of them and says that 20 matched
	if len(a.Maerkte) != 1 || len(a.Maerkte[0].Treffer) != 15 || a.Maerkte[0].Gefunden != 20 {
		t.Errorf("lidl: %d hits, %d found", len(a.Maerkte[0].Treffer), a.Maerkte[0].Gefunden)
	}
}
