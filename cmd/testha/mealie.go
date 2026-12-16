package main

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"image"
	"image/color"
	"image/png"
	"io"
	"math/rand/v2"
	"mime/multipart"
	"net/http"
	"net/url"
	"strings"
	"time"
)

// Mealie in the test environment, for the skill kochen-mealie
// (docs/spec/mealie-cooking.md, step 5): `testha up` makes an API token and
// puts in the three recipes the evals and the checks use.

// Mealie's own first account, as a fresh Mealie has it (its documentation,
// "Default credentials"); the test container only.
const (
	mealieUser     = "changeme@example.com"
	mealiePassword = "MyPassword"
	// mealieLocal is where the container answers on this machine.
	mealieLocal = "http://localhost:9925"
)

// mealieIngredient is a recipe's ingredient as the seed writes it: split
// (quantity, unit, food) or as text only (Text).
type mealieIngredient struct {
	Quantity   float64
	Unit, Food string
	Note, Text string
}

type mealieRecipe struct {
	Slug, Name  string
	Servings    float64
	TotalTime   string
	Ingredients []mealieIngredient
	// Steps are title and text.
	Steps [][2]string
	// Picture: the recipe gets a large picture (more than the device keeps).
	Picture bool
}

// mealieRecipes are the test recipes: "Pfannkuchen" finds two, "Gulasch" one;
// Pfannkuchen has split ingredients, one as text only, and a picture.
var mealieRecipes = []mealieRecipe{
	{Slug: "pfannkuchen", Name: "Pfannkuchen", Servings: 4, TotalTime: "30 Minuten", Picture: true,
		Ingredients: []mealieIngredient{{Quantity: 250, Unit: "g", Food: "Mehl"}, {Quantity: 0.5, Unit: "l", Food: "Milch"},
			{Quantity: 3, Food: "Eier", Note: "Größe M"}, {Text: "1 Prise Salz"}},
		Steps: [][2]string{{"Teig", "Mehl, Milch, Eier und Salz glatt rühren und den Teig 10 Minuten quellen lassen."},
			{"", "Eine Pfanne mit etwas Butter erhitzen, eine Kelle Teig hineingeben und von beiden Seiten goldbraun backen."}}},
	{Slug: "apfelpfannkuchen", Name: "Apfelpfannkuchen", Servings: 2, TotalTime: "40 Minuten",
		Ingredients: []mealieIngredient{{Quantity: 150, Unit: "g", Food: "Mehl"}, {Quantity: 2, Food: "Äpfel"},
			{Quantity: 0.25, Unit: "l", Food: "Milch"}, {Quantity: 2, Food: "Eier"}},
		Steps: [][2]string{{"", "Die Äpfel schälen und in dünne Scheiben schneiden."},
			{"", "Mehl, Milch und Eier zu einem Teig rühren."},
			{"", "Die Apfelscheiben in die Pfanne legen, Teig darübergießen und von beiden Seiten backen."}}},
	{Slug: "omas-gulasch", Name: "Omas Gulasch", Servings: 4, TotalTime: "2 Stunden",
		Ingredients: []mealieIngredient{{Quantity: 1, Unit: "kg", Food: "Rindfleisch"}, {Quantity: 3, Food: "Zwiebeln"},
			{Text: "Paprikapulver nach Geschmack"}},
		Steps: [][2]string{{"", "Das Fleisch in Würfel schneiden und portionsweise scharf anbraten."},
			{"", "Die Zwiebeln würfeln und mit dem Paprikapulver zum Fleisch geben."},
			{"Schmoren", "Mit Wasser ablöschen und zugedeckt 90 Minuten schmoren lassen."}}},
}

// mealie talks to the test Mealie with a token.
type mealie struct {
	base, token string
	client      *http.Client
}

func (m mealie) do(ctx context.Context, method, path string, body io.Reader, contentType string, out any) (int, error) {
	req, err := http.NewRequestWithContext(ctx, method, m.base+path, body)
	if err != nil {
		return 0, err
	}
	if m.token != "" {
		req.Header.Set("Authorization", "Bearer "+m.token)
	}
	if contentType != "" {
		req.Header.Set("Content-Type", contentType)
	}
	resp, err := m.client.Do(req)
	if err != nil {
		return 0, fmt.Errorf("%s %s: %w", method, path, err)
	}
	defer func() { _ = resp.Body.Close() }() // only read
	raw, err := io.ReadAll(io.LimitReader(resp.Body, 8<<20))
	if err != nil {
		return resp.StatusCode, fmt.Errorf("%s %s: %w", method, path, err)
	}
	if resp.StatusCode >= 300 {
		return resp.StatusCode, fmt.Errorf("%s %s: HTTP %d %s", method, path, resp.StatusCode, cut(string(raw), 200))
	}
	if out != nil {
		if err := json.Unmarshal(raw, out); err != nil {
			return resp.StatusCode, fmt.Errorf("%s %s: the answer does not read (%w): %s", method, path, err, cut(string(raw), 200))
		}
	}
	return resp.StatusCode, nil
}

func (m mealie) json(ctx context.Context, method, path string, in, out any) (int, error) {
	var body io.Reader
	if in != nil {
		b, err := json.Marshal(in)
		if err != nil {
			return 0, err
		}
		body = bytes.NewReader(b)
	}
	return m.do(ctx, method, path, body, "application/json", out)
}

// seedMealie waits for the test Mealie, makes its token when the one in
// testenv/.env does not work, and puts in the recipes.
func seedMealie(ctx context.Context, dir string, e env) error {
	m := mealie{base: mealieLocal, client: &http.Client{Timeout: 60 * time.Second}} // real time: a call to the container
	if err := waitForMealie(ctx, m); err != nil {
		return err
	}
	if e["MEALIE_URL"] == "" {
		e["MEALIE_URL"] = mealieLocal
	}
	m.token = e["MEALIE_TOKEN"]
	if _, err := m.json(ctx, "GET", "/api/users/self", nil, nil); m.token == "" || err != nil {
		token, err := mealieToken(ctx, m)
		if err != nil {
			return fmt.Errorf("mealie token: %w", err)
		}
		e["MEALIE_TOKEN"] = token
		m.token = token
		if err := e.save(dir); err != nil {
			return err
		}
	}
	for _, r := range mealieRecipes {
		if err := m.putRecipe(ctx, r); err != nil {
			return fmt.Errorf("mealie recipe %s: %w", r.Slug, err)
		}
	}
	return nil
}

func waitForMealie(ctx context.Context, m mealie) error {
	var last error
	for range 90 {
		if _, err := m.json(ctx, "GET", "/api/app/about", nil, nil); err == nil {
			return nil
		} else {
			last = err
		}
		select {
		case <-ctx.Done():
			return ctx.Err()
		case <-time.After(2 * time.Second): // real time: the container starting
		}
	}
	return fmt.Errorf("mealie does not answer at %s: %w", m.base, last)
}

// mealieToken logs in as Mealie's first account and makes a new API token.
func mealieToken(ctx context.Context, m mealie) (string, error) {
	form := url.Values{"username": {mealieUser}, "password": {mealiePassword}}
	var session struct {
		Token string `json:"access_token"`
	}
	if _, err := m.do(ctx, "POST", "/api/auth/token", strings.NewReader(form.Encode()), "application/x-www-form-urlencoded", &session); err != nil {
		return "", err
	}
	m.token = session.Token
	var made struct {
		Token string `json:"token"`
	}
	if _, err := m.json(ctx, "POST", "/api/users/api-tokens", map[string]string{"name": "mira " + time.Now().Format("2006-01-02 15:04")}, &made); err != nil {
		return "", err
	}
	if made.Token == "" {
		return "", errors.New("mealie made no token")
	}
	return made.Token, nil
}

// named finds a food or unit by its name, or makes it.
func (m mealie) named(ctx context.Context, kind, name string) (map[string]any, error) {
	var list struct {
		Items []map[string]any `json:"items"`
	}
	if _, err := m.json(ctx, "GET", "/api/"+kind+"?perPage=-1", nil, &list); err != nil {
		return nil, err
	}
	for _, it := range list.Items {
		if it["name"] == name {
			return it, nil
		}
	}
	in := map[string]any{"name": name}
	if kind == "units" {
		in["abbreviation"] = name
	}
	var made map[string]any
	_, err := m.json(ctx, "POST", "/api/"+kind, in, &made)
	return made, err
}

// putRecipe writes the recipe as it is meant to be, and its picture once.
func (m mealie) putRecipe(ctx context.Context, r mealieRecipe) error {
	var full map[string]any
	status, err := m.json(ctx, "GET", "/api/recipes/"+r.Slug, nil, &full)
	if status == http.StatusNotFound {
		if _, err := m.json(ctx, "POST", "/api/recipes", map[string]string{"name": r.Name}, nil); err != nil {
			return err
		}
		_, err = m.json(ctx, "GET", "/api/recipes/"+r.Slug, nil, &full)
	}
	if err != nil {
		return err
	}
	var ings []map[string]any
	for i, in := range r.Ingredients {
		ing := map[string]any{"quantity": in.Quantity, "note": in.Note, "unit": nil, "food": nil,
			"referenceId": fmt.Sprintf("00000000-0000-0000-0000-%012d", i+1)}
		if in.Text != "" {
			ing["quantity"], ing["note"], ing["originalText"] = 0, in.Text, in.Text
		}
		if in.Unit != "" {
			if ing["unit"], err = m.named(ctx, "units", in.Unit); err != nil {
				return err
			}
		}
		if in.Food != "" {
			if ing["food"], err = m.named(ctx, "foods", in.Food); err != nil {
				return err
			}
		}
		ings = append(ings, ing)
	}
	var steps []map[string]any
	for _, s := range r.Steps {
		steps = append(steps, map[string]any{"title": s[0], "text": s[1]})
	}
	full["recipeServings"], full["totalTime"] = r.Servings, r.TotalTime
	full["recipeIngredient"], full["recipeInstructions"] = ings, steps
	if _, err := m.json(ctx, "PUT", "/api/recipes/"+r.Slug, full, nil); err != nil {
		return err
	}
	if !r.Picture || full["image"] != nil && full["image"] != "" {
		return nil
	}
	return m.putPicture(ctx, r.Slug)
}

// putPicture uploads a picture larger than a TECHO5 device keeps (256 KB,
// 1280 by 800), so the check of Mealie's smaller picture means something.
func (m mealie) putPicture(ctx context.Context, slug string) error {
	img := image.NewRGBA(image.Rect(0, 0, 1600, 1000))
	rnd := rand.New(rand.NewPCG(1, 2)) // a fixed picture
	for y := range 1000 {
		for x := range 1600 {
			img.Set(x, y, color.RGBA{uint8(x / 7), uint8(y / 4), uint8(rnd.IntN(256)), 255})
		}
	}
	var pic bytes.Buffer
	if err := png.Encode(&pic, img); err != nil {
		return err
	}
	var body bytes.Buffer
	w := multipart.NewWriter(&body)
	part, err := w.CreateFormFile("image", slug+".png")
	if err != nil {
		return err
	}
	if _, err := part.Write(pic.Bytes()); err != nil {
		return err
	}
	if err := w.WriteField("extension", "png"); err != nil {
		return err
	}
	if err := w.Close(); err != nil {
		return err
	}
	_, err = m.do(ctx, "PUT", "/api/recipes/"+slug+"/image", &body, w.FormDataContentType(), nil)
	return err
}

// checkMealie: ML-07 and ML-08 (docs/spec/mealie-cooking.md, step 5), against
// the running test Mealie with the token in testenv/.env.
func checkMealie(ctx context.Context, e env) []check {
	seeded := check{id: "ML-07", what: "Mealie has the seeded recipes"}
	fits := check{id: "ML-08", what: "Mealie's smaller picture fits a TECHO5 device"}
	m := mealie{base: mealieLocal, token: e["MEALIE_TOKEN"], client: &http.Client{Timeout: 20 * time.Second}} // real time: a call to the container
	var found struct {
		Items []struct {
			Name string `json:"name"`
		} `json:"items"`
	}
	if _, err := m.json(ctx, "GET", "/api/recipes?search=Pfannkuchen&perPage=5", nil, &found); err != nil {
		seeded.detail, fits.detail = err.Error(), "no recipe"
		return []check{seeded, fits}
	}
	var names []string
	for _, it := range found.Items {
		names = append(names, it.Name)
	}
	var r struct {
		ID          string `json:"id"`
		Ingredients []struct {
			Quantity float64 `json:"quantity"`
			Food     any     `json:"food"`
		} `json:"recipeIngredient"`
	}
	_, err := m.json(ctx, "GET", "/api/recipes/pfannkuchen", nil, &r)
	split, text := 0, 0
	for _, in := range r.Ingredients {
		if in.Food != nil {
			split++
		} else if in.Quantity == 0 {
			text++
		}
	}
	seeded.ok = err == nil && len(names) == 2 && split > 0 && text > 0
	seeded.detail = fmt.Sprintf("found %v; Pfannkuchen: %d split, %d as text", names, split, text)
	if err != nil {
		seeded.detail = err.Error()
		return []check{seeded, fits}
	}
	// The picture without a token, as the device loads it.
	m.token = ""
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, m.base+"/api/media/recipes/"+r.ID+"/images/min-original.webp", nil)
	if err != nil {
		fits.detail = err.Error()
		return []check{seeded, fits}
	}
	resp, err := m.client.Do(req)
	if err != nil {
		fits.detail = err.Error()
		return []check{seeded, fits}
	}
	defer func() { _ = resp.Body.Close() }() // only read
	b, err := io.ReadAll(io.LimitReader(resp.Body, 4<<20))
	w, h, sizeErr := webpSize(b)
	fits.ok = err == nil && resp.StatusCode == http.StatusOK && sizeErr == nil && len(b) <= 256<<10 && w <= 1280 && h <= 800
	fits.detail = fmt.Sprintf("HTTP %d, %d bytes, %d × %d", resp.StatusCode, len(b), w, h)
	if sizeErr != nil {
		fits.detail += ": " + sizeErr.Error()
	}
	return []check{seeded, fits}
}

// webpSize reads a WebP's width and height from its header.
func webpSize(b []byte) (int, int, error) {
	if len(b) < 30 || string(b[0:4]) != "RIFF" || string(b[8:12]) != "WEBP" {
		return 0, 0, fmt.Errorf("not a WebP: %q", cut(string(b), 16))
	}
	le := func(p []byte) int {
		n := 0
		for i := len(p) - 1; i >= 0; i-- {
			n = n<<8 | int(p[i])
		}
		return n
	}
	switch string(b[12:16]) {
	case "VP8X":
		return 1 + le(b[24:27]), 1 + le(b[27:30]), nil
	case "VP8 ":
		return le(b[26:28]) & 0x3fff, le(b[28:30]) & 0x3fff, nil
	case "VP8L":
		bits := le(b[21:25])
		return bits&0x3fff + 1, bits>>14&0x3fff + 1, nil
	}
	return 0, 0, fmt.Errorf("a WebP of the kind %q", b[12:16])
}
