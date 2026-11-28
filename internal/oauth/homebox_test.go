package oauth_test

import (
	"context"
	"encoding/json"
	"fmt"
	"net/url"
	"slices"
	"strconv"
	"strings"
	"testing"

	"github.com/miraassist/mira-app/internal/i18n"
	"github.com/miraassist/mira-app/internal/skills"
	"github.com/miraassist/mira-app/internal/startools"
)

// The skill homebox against a fake HomeBox (docs/spec/homebox.md, step 2).

const homeboxURL = "http://homebox.example:7745"

type hbEntity struct {
	ID, Name, Parent, Asset, Desc string
	Place                         bool
	Qty                           int
}

// homeboxFake answers the calls the skill makes as HomeBox 0.27 does: a
// search among the things, or among the places with isLocation=true; what
// is in an entity; the path; create; move. It records every request.
type homeboxFake struct {
	ents   []*hbEntity
	status int    // when set, every answer has it
	types  string // the answer of entity-types; empty is Item and Location
	reqs   []string
	bodies []map[string]any
}

func (f *homeboxFake) get(id string) *hbEntity {
	for _, e := range f.ents {
		if e.ID == id {
			return e
		}
	}
	return nil
}

func (f *homeboxFake) summary(e *hbEntity) map[string]any {
	s := map[string]any{"id": e.ID, "name": e.Name, "assetId": e.Asset, "description": e.Desc, "quantity": e.Qty,
		"entityType": map[string]any{"isLocation": e.Place}}
	if p := f.get(e.Parent); p != nil {
		s["parent"] = map[string]any{"id": p.ID, "name": p.Name}
	}
	return s
}

func (f *homeboxFake) Request(_ context.Context, skill, method, raw string, body []byte) (int, []byte, error) {
	u, _ := url.Parse(raw)
	f.reqs = append(f.reqs, method+" "+strings.TrimPrefix(u.Path, "/api/v1/"))
	if skill != "homebox" || !strings.HasPrefix(raw, homeboxURL+"/api/v1/") {
		return 0, nil, fmt.Errorf("%s %s is not allowed", method, raw)
	}
	if f.status != 0 {
		return f.status, []byte(`{"error":"kaputt"}`), nil
	}
	path := strings.TrimPrefix(u.Path, "/api/v1/")
	answer := func(v any) (int, []byte, error) {
		b, _ := json.Marshal(v)
		return 200, b, nil
	}
	switch {
	case method == "GET" && path == "entities":
		q := u.Query()
		size, _ := strconv.Atoi(q.Get("pageSize"))
		places := q.Get("isLocation") == "true"
		var hits []map[string]any
		for _, e := range f.ents {
			switch {
			case q.Has("parentIds"):
				if e.Parent != q.Get("parentIds") {
					continue
				}
			case strings.HasPrefix(q.Get("q"), "#"):
				if "#"+e.Asset != q.Get("q") {
					continue
				}
			default:
				text := strings.ToLower(e.Name + " " + e.Desc)
				if e.Place != places || !strings.Contains(text, strings.ToLower(q.Get("q"))) {
					continue
				}
			}
			hits = append(hits, f.summary(e))
		}
		total := len(hits)
		if len(hits) > size {
			hits = hits[:size]
		}
		return answer(map[string]any{"page": -1, "pageSize": size, "total": total, "items": hits})
	case method == "GET" && strings.HasSuffix(path, "/path"):
		var way []map[string]any
		for e := f.get(strings.TrimSuffix(strings.TrimPrefix(path, "entities/"), "/path")); e != nil; e = f.get(e.Parent) {
			way = append([]map[string]any{{"id": e.ID, "name": e.Name}}, way...)
		}
		return answer(way)
	case method == "GET" && path == "entity-types":
		if f.types == "" {
			return 200, []byte(`[{"id":"t-item","name":"Item","isLocation":false},{"id":"t-wo","name":"Bereich","isLocation":true},{"id":"t-loc","name":"Location","isLocation":true}]`), nil
		}
		return 200, []byte(f.types), nil
	case method == "POST" && path == "entities":
		var b map[string]any
		_ = json.Unmarshal(body, &b)
		f.bodies = append(f.bodies, b)
		parent, _ := b["parentId"].(string)
		name, _ := b["name"].(string)
		f.ents = append(f.ents, &hbEntity{ID: fmt.Sprint("neu", len(f.ents)), Name: name, Parent: parent, Place: b["entityTypeId"] == "t-loc"})
		return answer(map[string]any{"id": "neu"})
	case method == "PATCH" && strings.HasPrefix(path, "entities/"):
		var b map[string]any
		_ = json.Unmarshal(body, &b)
		f.bodies = append(f.bodies, b)
		if e := f.get(strings.TrimPrefix(path, "entities/")); e != nil {
			e.Parent, _ = b["parentId"].(string)
		}
		return answer(map[string]any{})
	}
	return 404, []byte("404 page not found"), nil
}

// newHomebox is a house: Attic › pi Box with two Raspberry Pis, one in
// Basement too; Keller › Regal 2; a Leiter in Keller; a Garage.
func newHomebox() *homeboxFake {
	return &homeboxFake{ents: []*hbEntity{
		{ID: "attic", Name: "Attic", Place: true, Asset: "000-001"},
		{ID: "pibox", Name: "pi Box", Parent: "attic", Place: true, Asset: "000-009"},
		{ID: "pibox2", Name: "Pi Box 2", Parent: "attic", Place: true, Asset: "000-010"},
		{ID: "pi1", Name: "Raspberry Pi 3 Model A+", Parent: "pibox", Asset: "000-019", Qty: 1, Desc: "Single-board computer"},
		{ID: "pi2", Name: "Raspberry Pi 3 Model A+", Parent: "basement", Asset: "000-024", Qty: 1},
		{ID: "pi5", Name: "Raspberry Pi 5", Parent: "pibox", Asset: "000-030", Qty: 2},
		{ID: "basement", Name: "Basement", Place: true, Asset: "000-002"},
		{ID: "keller", Name: "Keller", Place: true, Asset: "000-003"},
		{ID: "regal2", Name: "Regal 2", Parent: "keller", Place: true, Asset: "000-004"},
		{ID: "leiter", Name: "Leiter", Parent: "keller", Asset: "000-040", Qty: 1},
		{ID: "garage", Name: "Garage", Place: true, Asset: "000-005"},
	}}
}

func homeboxSkill(t *testing.T, vals map[string]any) (skills.Skill, []skills.Problem) {
	t.Helper()
	loaded, problems := skills.Load([]string{"../../skills"}, map[string]map[string]any{"homebox": vals})
	if len(loaded) != 1 {
		return skills.Skill{}, problems
	}
	return loaded[0], problems
}

func runHomebox(t *testing.T, f *homeboxFake, tool, args string) (map[string]any, error) {
	t.Helper()
	sk, problems := homeboxSkill(t, map[string]any{"url": homeboxURL, "token": "abc"})
	if len(problems) > 0 {
		t.Fatalf("homebox did not load: %v", problems)
	}
	res := sk.Starlark.Call(context.Background(), tool, json.RawMessage(args), startools.Env{Requester: f,
		Writes: tool == "eintragen" || tool == "umlagern" || tool == "ort_anlegen"})
	if res.Err != nil {
		return nil, res.Err
	}
	var out map[string]any
	if err := json.Unmarshal([]byte(res.Text), &out); err != nil {
		t.Fatalf("%s: %q", tool, res.Text)
	}
	return out, nil
}

// HB-01 The skill reaches HomeBox with the key from its settings
func TestHB01_TheSkillReachesHomeBoxWithTheKeyFromItsSettings(t *testing.T) {
	// Given the skill homebox with the url and the token "abc"
	sk, problems := homeboxSkill(t, map[string]any{"url": homeboxURL, "token": "abc"})
	// When the skills load
	if len(problems) > 0 || sk.Starlark == nil {
		t.Fatalf("problems %v", problems)
	}
	// Then its api prefix is the url's /api/v1/ with GET, POST and PATCH and the token "abc"
	if len(sk.API) != 1 || sk.API[0].URL != homeboxURL+"/api/v1/" || sk.API[0].Token != "abc" ||
		strings.Join(sk.API[0].Methods, ",") != "GET,POST,PATCH" {
		t.Errorf("api %+v", sk.API)
	}
	// And it has the tools suchen, inhalt, eintragen and umlagern, of which eintragen and umlagern write
	var names []string
	for _, tl := range sk.Starlark.Tools {
		names = append(names, tl.Name)
	}
	if slices.Sort(names); strings.Join(names, ",") != "eintragen,inhalt,ort_anlegen,suchen,umlagern" {
		t.Errorf("tools %v", names)
	}
	if strings.Join(sk.Writes, ",") != "eintragen,umlagern,ort_anlegen" {
		t.Errorf("writes %v", sk.Writes)
	}
	// And without a url or a token the skill does not start, the problem naming the setting
	for _, vals := range []map[string]any{{"token": "abc"}, {"url": homeboxURL}} {
		_, problems := homeboxSkill(t, vals)
		missing := "url"
		if vals["url"] != nil {
			missing = "token"
		}
		if len(problems) != 1 || !strings.Contains(problems[0].Text(i18n.DE), missing) {
			t.Errorf("without %s: %v", missing, problems)
		}
	}
}

// HB-02 A search names each thing with its place
func TestHB02_ASearchNamesEachThingWithItsPlace(t *testing.T) {
	// Given HomeBox has two things matching "raspberry pi 3", one in Attic › pi Box
	f := newHomebox()
	// When suchen runs
	out, err := runHomebox(t, f, "suchen", `{"begriff":"raspberry pi 3"}`)
	if err != nil {
		t.Fatal(err)
	}
	// Then the answer names both with quantity and the place
	d := out["dinge"].([]any)
	first := d[0].(map[string]any)
	if out["treffer"] != 2.0 || len(d) != 2 || first["ort"] != "Attic › pi Box" || first["anzahl"] != 1.0 ||
		d[1].(map[string]any)["ort"] != "Basement" || first["beschreibung"] != "Single-board computer" {
		t.Errorf("answer %v", out)
	}
	// And with more than five hits it names five and how many more there are
	for i := range 6 {
		f.ents = append(f.ents, &hbEntity{ID: fmt.Sprint("k", i), Name: fmt.Sprint("Kabel ", i), Parent: "keller", Qty: 1})
	}
	if out, _ := runHomebox(t, f, "suchen", `{"begriff":"kabel"}`); len(out["dinge"].([]any)) != 5 || out["weitere"] != 1.0 {
		t.Errorf("six cables: %v", out)
	}
	// And a place matching "attic" is found when no thing matches, as a place
	if out, _ := runHomebox(t, f, "suchen", `{"begriff":"attic"}`); out["treffer"] != 1.0 ||
		out["dinge"].([]any)[0].(map[string]any)["ist_ort"] != true {
		t.Errorf("attic: %v", out)
	}
	// And with none it is a hint that nothing is called so, saying the entries may be in another language
	if out, _ := runHomebox(t, f, "suchen", `{"begriff":"Akkuschrauber"}`); out["treffer"] != 0.0 ||
		!strings.Contains(fmt.Sprint(out["hinweis"]), "anderen Sprache") {
		t.Errorf("none: %v", out)
	}
}

// HB-03 What is in a place
func TestHB03_WhatIsInAPlace(t *testing.T) {
	// Given a place "pi Box" with two things in it
	f := newHomebox()
	// When inhalt("pi box") runs
	out, err := runHomebox(t, f, "inhalt", `{"ort":"pi box"}`)
	if err != nil {
		t.Fatal(err)
	}
	// Then the answer is the place's path and the things with their quantity
	d := out["dinge"].([]any)
	if out["ort"] != "Attic › pi Box" || len(d) != 2 || d[1].(map[string]any)["anzahl"] != 2.0 {
		t.Errorf("answer %v", out)
	}
}

// HB-04 More than one fits
func TestHB04_MoreThanOneFits(t *testing.T) {
	// Given two things called "Raspberry Pi 3 Model A+" in different places
	f := newHomebox()
	// When umlagern("Raspberry Pi 3 Model A+", "Attic") runs
	out, err := runHomebox(t, f, "umlagern", `{"ding":"Raspberry Pi 3 Model A+","ort":"Attic"}`)
	if err != nil {
		t.Fatal(err)
	}
	// Then nothing is changed and the answer is a hint with both, each with its place and its asset id
	k := out["kandidaten"].([]any)
	if len(f.bodies) != 0 || len(k) != 2 || k[0].(map[string]any)["ort"] != "pi Box" ||
		k[1].(map[string]any)["kennung"] != "#000-024" || !strings.Contains(fmt.Sprint(out["hinweis"]), "nichts geändert") {
		t.Errorf("answer %v, bodies %v", out, f.bodies)
	}
	// And umlagern("#000-019", "Attic") moves the one with that asset id
	if _, err := runHomebox(t, f, "umlagern", `{"ding":"#000-019","ort":"Attic"}`); err != nil || f.get("pi1").Parent != "attic" ||
		f.get("pi2").Parent != "basement" {
		t.Errorf("by asset id: %v, %v", err, f.bodies)
	}
	// And for a place the places are searched first, the things only when no place fits
	f = newHomebox()
	f.ents = append(f.ents, &hbEntity{ID: "kiste", Name: "Garage Kiste", Qty: 1}, &hbEntity{ID: "werkzeug", Name: "Werkzeugkoffer", Qty: 1})
	if out, _ := runHomebox(t, f, "umlagern", `{"ding":"Leiter","ort":"garage"}`); out["nach"] != "Garage" {
		t.Errorf("place first: %v", out)
	}
	if out, _ := runHomebox(t, f, "umlagern", `{"ding":"Leiter","ort":"Werkzeugkoffer"}`); out["nach"] != "Werkzeugkoffer" {
		t.Errorf("a thing that holds others: %v", out)
	}
}

// HB-05 Entering a thing
func TestHB05_EnteringAThing(t *testing.T) {
	// Given a place "Regal 2" in "Keller"
	f := newHomebox()
	// When eintragen("Bohrmaschine", "Regal 2", anzahl = 2) runs
	out, err := runHomebox(t, f, "eintragen", `{"name":"Bohrmaschine","ort":"Regal 2","anzahl":2}`)
	if err != nil {
		t.Fatal(err)
	}
	// Then HomeBox gets one POST with the name, the place as parentId and the quantity 2, without a type
	var posts []string
	for _, r := range f.reqs {
		if strings.HasPrefix(r, "POST") {
			posts = append(posts, r)
		}
	}
	if len(posts) != 1 || len(f.bodies) != 1 || f.bodies[0]["name"] != "Bohrmaschine" || f.bodies[0]["parentId"] != "regal2" ||
		f.bodies[0]["quantity"] != 2.0 || f.bodies[0]["entityTypeId"] != nil {
		t.Errorf("posts %v, bodies %v", posts, f.bodies)
	}
	// And the answer names the thing and "Keller › Regal 2"
	if out["eingetragen"] != "Bohrmaschine" || out["ort"] != "Keller › Regal 2" {
		t.Errorf("answer %v", out)
	}
	// And a place that is not found enters nothing and is a hint
	f = newHomebox()
	if out, err := runHomebox(t, f, "eintragen", `{"name":"Bohrmaschine","ort":"Dachboden"}`); err != nil || len(f.bodies) != 0 ||
		!strings.Contains(fmt.Sprint(out["hinweis"]), "nichts eingetragen") {
		t.Errorf("no place: %v %v %v", out, err, f.bodies)
	}
	if _, err := runHomebox(t, f, "eintragen", `{"name":"x","ort":"Keller","anzahl":0}`); err == nil {
		t.Error("anzahl 0 entered")
	}
}

// HB-06 Moving a thing
func TestHB06_MovingAThing(t *testing.T) {
	// Given a thing "Leiter" in "Keller" and a place "Garage"
	f := newHomebox()
	// When umlagern("Leiter", "Garage") runs
	out, err := runHomebox(t, f, "umlagern", `{"ding":"Leiter","ort":"Garage"}`)
	if err != nil {
		t.Fatal(err)
	}
	// Then HomeBox gets one PATCH of the Leiter with the Garage as parentId
	var patches []string
	for _, r := range f.reqs {
		if strings.HasPrefix(r, "PATCH") {
			patches = append(patches, r)
		}
	}
	if len(patches) != 1 || patches[0] != "PATCH entities/leiter" || f.bodies[0]["parentId"] != "garage" || f.bodies[0]["id"] != "leiter" {
		t.Errorf("patches %v, bodies %v", patches, f.bodies)
	}
	// And the answer names the thing, "Keller" and "Garage"
	if out["umgelagert"] != "Leiter" || out["von"] != "Keller" || out["nach"] != "Garage" {
		t.Errorf("answer %v", out)
	}
}

// HB-07 HomeBox's errors become sentences
func TestHB07_HomeBoxsErrorsBecomeSentences(t *testing.T) {
	for status, want := range map[int]string{401: "HomeBox lehnt den Schlüssel ab", 500: "HomeBox antwortet mit Fehler 500: {\"error\":\"kaputt\"}"} {
		// Given HomeBox answers with the status
		f := newHomebox()
		f.status = status
		// When a tool runs
		_, err := runHomebox(t, f, "suchen", `{"begriff":"leiter"}`)
		// Then its error is the sentence
		if err == nil || !strings.Contains(err.Error(), want) {
			t.Errorf("%d: %v", status, err)
		}
	}
}

// HB-08 Creating a place in a place
func TestHB08_CreatingAPlaceInAPlace(t *testing.T) {
	// Given a place "Keller" without a "Regal 2"
	f := newHomebox()
	f.ents = slices.DeleteFunc(f.ents, func(e *hbEntity) bool { return e.ID == "regal2" })
	// When ort_anlegen("Regal 2", "Keller") runs
	out, err := runHomebox(t, f, "ort_anlegen", `{"name":"Regal 2","in_ort":"Keller"}`)
	if err != nil {
		t.Fatal(err)
	}
	// Then HomeBox gets one POST with the name, the Keller as parentId and the type of a place named "Location"
	if len(f.bodies) != 1 || f.bodies[0]["name"] != "Regal 2" || f.bodies[0]["parentId"] != "keller" || f.bodies[0]["entityTypeId"] != "t-loc" {
		t.Errorf("bodies %v", f.bodies)
	}
	// And the answer is "Keller › Regal 2"
	if out["angelegt"] != "Keller › Regal 2" {
		t.Errorf("answer %v", out)
	}
	// And ort_anlegen("Garage 2") creates a place at the top, without a parentId
	if out, err := runHomebox(t, f, "ort_anlegen", `{"name":"Garage 2"}`); err != nil || out["angelegt"] != "Garage 2" ||
		len(f.bodies) != 2 || f.bodies[1]["parentId"] != nil {
		t.Errorf("top: %v %v %v", out, err, f.bodies)
	}
	// The new place takes the thing.
	if out, _ := runHomebox(t, f, "eintragen", `{"name":"Bohrmaschine","ort":"Regal 2"}`); out["ort"] != "Keller › Regal 2" {
		t.Errorf("entering into it: %v", out)
	}
}

// HB-09 Entering into a place that does not exist offers to create it
func TestHB09_EnteringIntoAPlaceThatDoesNotExistOffersToCreateIt(t *testing.T) {
	// Given no place "Regal 3"
	f := newHomebox()
	// When eintragen("Bohrmaschine", "Regal 3") runs
	out, err := runHomebox(t, f, "eintragen", `{"name":"Bohrmaschine","ort":"Regal 3"}`)
	// Then nothing is created and the hint says the place does not exist and to ask whether to create it with ort_anlegen
	h := fmt.Sprint(out["hinweis"])
	if err != nil || len(f.bodies) != 0 || !strings.Contains(h, "gibt es in HomeBox nicht") || !strings.Contains(h, "homebox__ort_anlegen") {
		t.Errorf("%v %v %v", out, err, f.bodies)
	}
	// The same for moving.
	if out, _ := runHomebox(t, f, "umlagern", `{"ding":"Leiter","ort":"Regal 3"}`); !strings.Contains(fmt.Sprint(out["hinweis"]), "homebox__ort_anlegen") {
		t.Errorf("umlagern: %v", out)
	}
	// A thing that is not found is no place to create.
	if out, _ := runHomebox(t, f, "umlagern", `{"ding":"Hammer","ort":"Garage"}`); strings.Contains(fmt.Sprint(out["hinweis"]), "anlegen") {
		t.Errorf("thing: %v", out)
	}
}

// HB-10 Only the innermost place is created
func TestHB10_OnlyTheInnermostPlaceIsCreated(t *testing.T) {
	// Given no place "Dachboden"
	f := newHomebox()
	// When ort_anlegen("Kiste 3", "Dachboden") runs
	out, err := runHomebox(t, f, "ort_anlegen", `{"name":"Kiste 3","in_ort":"Dachboden"}`)
	// Then nothing is created and the hint says the Dachboden is missing too
	if err != nil || len(f.bodies) != 0 || !strings.Contains(fmt.Sprint(out["hinweis"]), "„Dachboden“") ||
		!strings.Contains(fmt.Sprint(out["hinweis"]), "nichts angelegt") {
		t.Errorf("%v %v %v", out, err, f.bodies)
	}
	// And ort_anlegen("Regal 2", "Keller") where the Keller already has a "Regal 2" creates nothing and says it is there
	if out, _ := runHomebox(t, f, "ort_anlegen", `{"name":"regal 2","in_ort":"Keller"}`); len(f.bodies) != 0 ||
		!strings.Contains(fmt.Sprint(out["hinweis"]), "Keller › Regal 2 gibt es schon") {
		t.Errorf("there: %v %v", out, f.bodies)
	}
	// And without a type of a place in HomeBox the tool's error is "HomeBox hat keinen Typ für Orte"
	f.types = `[{"id":"t-item","name":"Item","isLocation":false}]`
	if _, err := runHomebox(t, f, "ort_anlegen", `{"name":"Kiste 3","in_ort":"Keller"}`); err == nil || !strings.Contains(err.Error(), "keinen Typ für Orte") {
		t.Errorf("no type: %v", err)
	}
}
