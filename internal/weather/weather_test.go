package weather

import (
	"context"
	"encoding/json"
	"errors"
	"strings"
	"testing"
	"time"

	"github.com/miraassist/mira-app/internal/clock"
	"github.com/miraassist/mira-app/internal/i18n"
	"github.com/miraassist/mira-app/internal/testsupport/logcap"
	"github.com/miraassist/mira-app/internal/tools"
)

var berlin = mustLoc("Europe/Berlin")

func mustLoc(name string) *time.Location {
	l, err := time.LoadLocation(name)
	if err != nil {
		panic(err)
	}
	return l
}

// now is Saturday, 5 December 2026, 13:00 in Berlin.
var now = time.Date(2026, 12, 5, 13, 0, 0, 0, berlin)

// home is an exposed weather in °C, mm and km/h with daily and hourly
// forecasts, as Met.no's.
var home = Entity{ID: "weather.forecast_home", Name: "Forecast Home", State: "cloudy", Features: featureDaily | featureHourly,
	Attributes: map[string]any{"temperature": -0.4, "temperature_unit": "°C", "precipitation_unit": "mm", "wind_speed_unit": "km/h"}}

// metDaily is Met.no's daily forecast as Home Assistant answers it (cut down).
const metDaily = `{"weather.forecast_home":{"forecast":[
 {"condition":"cloudy","datetime":"2026-12-05T11:00:00+00:00","wind_bearing":90,"temperature":1.2,"templow":-1.4,"wind_speed":12.2,"precipitation":0.0,"precipitation_probability":5},
 {"condition":"rainy","datetime":"2026-12-06T11:00:00+00:00","temperature":5.0,"templow":2.0,"wind_speed":30,"wind_gust_speed":61.6,"precipitation":4.24,"precipitation_probability":80},
 {"condition":"sunny","datetime":"2026-12-07T11:00:00+00:00","temperature":3,"templow":-2}]}}`

// fakeHA answers the entities and forecasts a test gives, and keeps what
// was asked.
type fakeHA struct {
	entities []Entity
	answer   map[string]string // form -> response
	err      error
	asked    []string // entity/form
}

func (f *fakeHA) tool(t *testing.T) (*Weather, *logcap.Lines) {
	t.Helper()
	log, lines := logcap.Logger()
	w := New(Options{Lang: i18n.DE, Clock: clock.NewFake(now), Location: berlin, Logger: log,
		Entities: func(context.Context) ([]Entity, error) { return f.entities, nil },
		Forecast: func(_ context.Context, entity, form string) (json.RawMessage, error) {
			f.asked = append(f.asked, entity+"/"+form)
			if f.err != nil {
				return nil, f.err
			}
			return json.RawMessage(f.answer[form]), nil
		}})
	return w, lines
}

func call(t *testing.T, w *Weather, args map[string]any) (string, error) {
	t.Helper()
	raw, _ := json.Marshal(args)
	return w.run(context.Background(), tools.Invocation{Args: raw})
}

func mustContain(t *testing.T, out string, want ...string) {
	t.Helper()
	for _, s := range want {
		if !strings.Contains(out, s) {
			t.Errorf("answer lacks %q:\n%s", s, out)
		}
	}
}

// WT-01: each day with weekday and date, today and tomorrow marked, its
// values in words and units, and the weather now.
func TestWT01_ADaysForecastWithItsDateAndTheWeatherNow(t *testing.T) {
	f := &fakeHA{entities: []Entity{home}, answer: map[string]string{Daily: metDaily}}
	w, _ := f.tool(t)
	out, err := call(t, w, map[string]any{"from": "heute", "to": "morgen"})
	if err != nil {
		t.Fatal(err)
	}
	mustContain(t, out,
		"Wetter: Forecast Home\n",
		"Jetzt: bewölkt, 0 °C\n",
		"Samstag, 5. Dezember 2026 (heute): bewölkt, -1 bis 1 °C, Niederschlagswahrscheinlichkeit 5 %\n",
		"Sonntag, 6. Dezember 2026 (morgen): Regen, 2 bis 5 °C, Niederschlag 4,2 mm, Niederschlagswahrscheinlichkeit 80 %, Böen bis 62 km/h")
	if strings.Contains(out, "Montag") {
		t.Errorf("a day not asked is in the answer:\n%s", out)
	}
	if strings.Contains(out, "Niederschlag 0") {
		t.Errorf("no precipitation is said as a value:\n%s", out)
	}
	if len(f.asked) != 1 || f.asked[0] != "weather.forecast_home/daily" {
		t.Errorf("asked %v, want one daily forecast", f.asked)
	}
}

func TestWT01_WithoutTodayNoNowLine(t *testing.T) {
	f := &fakeHA{entities: []Entity{home}, answer: map[string]string{Daily: metDaily}}
	w, _ := f.tool(t)
	out, err := call(t, w, map[string]any{"from": "morgen"})
	if err != nil {
		t.Fatal(err)
	}
	if strings.Contains(out, "Jetzt") || strings.Contains(out, "Samstag") {
		t.Errorf("tomorrow alone has a line of today:\n%s", out)
	}
}

func TestWT01_InEnglish(t *testing.T) {
	f := &fakeHA{entities: []Entity{home}, answer: map[string]string{Daily: metDaily}}
	w, _ := f.tool(t)
	raw, _ := json.Marshal(map[string]any{"from": "tomorrow"})
	out, err := w.run(i18n.WithLang(context.Background(), i18n.EN), tools.Invocation{Args: raw})
	if err != nil {
		t.Fatal(err)
	}
	mustContain(t, out, "Sunday, 6 December 2026 (tomorrow): rain, 2 to 5 °C, precipitation 4.2 mm, chance of precipitation 80 %, gusts up to 62 km/h")
}

func TestWT01_TheToolIsTheSkillsAndOnlyReads(t *testing.T) {
	tool := New(Options{Lang: i18n.DE}).Tool()
	if tool.Name != ToolName || tool.Skill != Skill || !tool.ReadOnly || tool.WebContent {
		t.Errorf("tool %+v", tool)
	}
	if !json.Valid([]byte(tool.Schema)) {
		t.Errorf("schema is no JSON: %s", tool.Schema)
	}
	if m := i18n.Missing(catalog); len(m) > 0 {
		t.Errorf("texts missing: %v", m)
	}
	for _, l := range i18n.All {
		for c := range conditions[i18n.DE] {
			if conditions[l][c] == "" {
				t.Errorf("condition %s has no words in %s", c, l)
			}
		}
	}
}

// WT-02: wind is said from 50 km/h on, converted from the entity's unit.
func TestWT02_WindOnlyWhenItIsNotable(t *testing.T) {
	ms := home
	ms.Attributes = map[string]any{"temperature_unit": "°C", "wind_speed_unit": "m/s"}
	f := &fakeHA{entities: []Entity{ms}, answer: map[string]string{Daily: `{"weather.forecast_home":{"forecast":[
	 {"condition":"windy","datetime":"2026-12-06T11:00:00+00:00","temperature":5,"wind_gust_speed":15},
	 {"condition":"cloudy","datetime":"2026-12-07T11:00:00+00:00","temperature":5,"wind_gust_speed":8,"wind_speed":5}]}}`}}
	w, _ := f.tool(t)
	out, err := call(t, w, map[string]any{"from": "morgen", "to": "montag"})
	if err != nil {
		t.Fatal(err)
	}
	mustContain(t, out, "windig, 5 °C, Böen bis 15 m/s\n")
	if strings.Contains(out, "8 m/s") || strings.Contains(out, "Wind bis") {
		t.Errorf("gusts of 8 m/s (29 km/h) are said:\n%s", out)
	}

	mph := home
	mph.Attributes = map[string]any{"temperature_unit": "°F", "wind_speed_unit": "mph"}
	f = &fakeHA{entities: []Entity{mph}, answer: map[string]string{Daily: `{"weather.forecast_home":{"forecast":[
	 {"condition":"windy","datetime":"2026-12-06T17:00:00+00:00","temperature":41,"wind_speed":35}]}}`}}
	w, _ = f.tool(t)
	if out, err = call(t, w, map[string]any{"from": "morgen"}); err != nil {
		t.Fatal(err)
	}
	mustContain(t, out, "windig, 41 °F, Wind bis 35 mph")
}

func TestWT02_AnUnknownWindUnitIsLeftOutWithATrace(t *testing.T) {
	odd := home
	odd.Attributes = map[string]any{"temperature_unit": "°C", "wind_speed_unit": "Beaufort"}
	f := &fakeHA{entities: []Entity{odd}, answer: map[string]string{Daily: `{"weather.forecast_home":{"forecast":[
	 {"condition":"windy","datetime":"2026-12-06T11:00:00+00:00","temperature":5,"wind_speed":9}]}}`}}
	w, lines := f.tool(t)
	out, err := call(t, w, map[string]any{"from": "morgen"})
	if err != nil {
		t.Fatal(err)
	}
	if strings.Contains(out, "Beaufort") {
		t.Errorf("wind of an unknown unit is said:\n%s", out)
	}
	if lines.Line("wind left out", "weather.forecast_home", "Beaufort") == "" {
		t.Errorf("no trace of the unknown unit:\n%s", lines)
	}
}

// nws is the National Weather Service's twice_daily forecast as Home
// Assistant writes it (components/nws/weather.py): startTime with its
// offset, is_daytime, temperature without templow.
var nws = Entity{ID: "weather.kjfk", Name: "KJFK", State: "rainy", Features: featureHourly | featureTwiceDaily,
	Attributes: map[string]any{"temperature": 65.0, "temperature_unit": "°F", "wind_speed_unit": "mph"}}

const nwsTwice = `{"weather.kjfk":{"forecast":[
 {"detailed_description":"A chance of rain showers.","short_description":"Chance Rain Showers","datetime":"2026-12-06T06:00:00-05:00","is_daytime":true,"condition":"rainy","precipitation_probability":46,"temperature":65,"wind_bearing":180,"wind_speed":10},
 {"datetime":"2026-12-06T18:00:00-05:00","is_daytime":false,"condition":"cloudy","precipitation_probability":2,"temperature":47,"wind_speed":5}]}}`

// WT-03: an entity without daily is asked for twice_daily; a date comes
// with its day and its night.
func TestWT03_DayAndNightWhereThereIsNoDailyForecast(t *testing.T) {
	f := &fakeHA{entities: []Entity{nws}, answer: map[string]string{TwiceDaily: nwsTwice}}
	log, _ := logcap.Logger()
	ny := mustLoc("America/New_York")
	w := New(Options{Lang: i18n.DE, Clock: clock.NewFake(time.Date(2026, 12, 5, 9, 0, 0, 0, ny)), Location: ny, Logger: log,
		Entities: func(context.Context) ([]Entity, error) { return f.entities, nil },
		Forecast: func(_ context.Context, entity, form string) (json.RawMessage, error) {
			f.asked = append(f.asked, entity+"/"+form)
			return json.RawMessage(f.answer[form]), nil
		}})
	out, err := call(t, w, map[string]any{"from": "morgen"})
	if err != nil {
		t.Fatal(err)
	}
	if len(f.asked) != 1 || f.asked[0] != "weather.kjfk/twice_daily" {
		t.Errorf("asked %v, want twice_daily", f.asked)
	}
	mustContain(t, out, "Sonntag, 6. Dezember 2026 (morgen): tagsüber Regen, 65 °F, Niederschlagswahrscheinlichkeit 46 %; nachts bewölkt, 47 °F, Niederschlagswahrscheinlichkeit 2 %")
}

// hourlyToday has clouds until 14, rain from 14 to 17, then clouds, each
// hour as Home Assistant writes it in UTC.
func hourlyToday() string {
	var b strings.Builder
	b.WriteString(`{"weather.forecast_home":{"forecast":[`)
	for h := 11; h < 23; h++ { // 12:00 to 23:00 Berlin
		cond, prob, rain := "cloudy", 10, 0.0
		if h >= 13 && h < 16 { // 14 to 17 Berlin
			cond, prob, rain = "rainy", 60+5*(h-13), 0.7
		}
		e, _ := json.Marshal(map[string]any{"datetime": time.Date(2026, 12, 5, h, 0, 0, 0, time.UTC).Format(time.RFC3339),
			"condition": cond, "temperature": 5 + float64(h%2), "precipitation": rain, "precipitation_probability": prob})
		if h > 11 {
			b.WriteString(",")
		}
		b.Write(e)
	}
	b.WriteString(`]}}`)
	return b.String()
}

// WT-04: the hours with the same condition are one line; hourly is bounded
// to two days.
func TestWT04_HourByHourGroupedForAtMostTwoDays(t *testing.T) {
	f := &fakeHA{entities: []Entity{home}, answer: map[string]string{Hourly: hourlyToday()}}
	w, _ := f.tool(t)
	out, err := call(t, w, map[string]any{"from": "heute", "hourly": true})
	if err != nil {
		t.Fatal(err)
	}
	if len(f.asked) != 1 || f.asked[0] != "weather.forecast_home/hourly" {
		t.Errorf("asked %v, want hourly", f.asked)
	}
	mustContain(t, out,
		"Samstag, 5. Dezember 2026 (heute):\n",
		"- 13–14 Uhr: bewölkt, 5 °C, Niederschlagswahrscheinlichkeit bis 10 %\n",
		"- 14–17 Uhr: Regen, 5 bis 6 °C, Niederschlag 2,1 mm, Niederschlagswahrscheinlichkeit bis 70 %\n",
		"- 17–24 Uhr: bewölkt, 5 bis 6 °C, Niederschlagswahrscheinlichkeit bis 10 %")
	if strings.Contains(out, "12–") {
		t.Errorf("an hour that is over is said:\n%s", out)
	}

	f.asked = nil
	_, err = call(t, w, map[string]any{"from": "heute", "to": "montag", "hourly": true})
	if err == nil || !strings.Contains(err.Error(), "höchstens 2 Tage") {
		t.Errorf("hourly for three days: %v", err)
	}
	if len(f.asked) != 0 {
		t.Errorf("Home Assistant was asked: %v", f.asked)
	}
}

func TestWT04_AnEntityWithoutHourlyIsSaid(t *testing.T) {
	daily := home
	daily.Features = featureDaily
	f := &fakeHA{entities: []Entity{daily}}
	w, _ := f.tool(t)
	_, err := call(t, w, map[string]any{"hourly": true})
	if err == nil || !strings.Contains(err.Error(), "weather.forecast_home") || !strings.Contains(err.Error(), "hourly") {
		t.Errorf("err %v, want the entity and the form hourly", err)
	}
	if len(f.asked) != 0 {
		t.Errorf("Home Assistant was asked: %v", f.asked)
	}
}

// WT-05: a day beyond the forecast gets a line with how far it reaches.
func TestWT05_ADayBeyondTheForecastIsSaid(t *testing.T) {
	f := &fakeHA{entities: []Entity{home}, answer: map[string]string{Daily: metDaily}}
	w, _ := f.tool(t)
	out, err := call(t, w, map[string]any{"from": "2026-12-24"})
	if err != nil {
		t.Fatal(err)
	}
	mustContain(t, out, "Für Donnerstag, 24. Dezember 2026 gibt es keine Vorhersage; sie reicht von Samstag, 5. Dezember 2026 bis Montag, 7. Dezember 2026.")

	out, err = call(t, w, map[string]any{"from": "montag", "to": "2026-12-10"})
	if err != nil {
		t.Fatal(err)
	}
	mustContain(t, out, "Montag, 7. Dezember 2026: sonnig, -2 bis 3 °C\n",
		"Für Dienstag, 8. Dezember 2026 bis Donnerstag, 10. Dezember 2026 gibt es keine Vorhersage")
}

// WT-06: no weather, several, and one named.
func TestWT06_WhichWeather(t *testing.T) {
	f := &fakeHA{}
	w, _ := f.tool(t)
	_, err := call(t, w, nil)
	if err == nil || !strings.Contains(err.Error(), "kein Wetter für Assist freigegeben") {
		t.Errorf("none exposed: %v", err)
	}
	if len(f.asked) != 0 {
		t.Errorf("Home Assistant was asked: %v", f.asked)
	}

	office := Entity{ID: "weather.buero", Name: "Büro", State: "sunny", Features: featureDaily,
		Attributes: map[string]any{"temperature_unit": "°C"}}
	f = &fakeHA{entities: []Entity{home, office}, answer: map[string]string{Daily: `{"weather.buero":{"forecast":[
	 {"condition":"sunny","datetime":"2026-12-05T11:00:00+00:00","temperature":7,"templow":1}]}}`}}
	w, _ = f.tool(t)
	_, err = call(t, w, nil)
	if err == nil || !strings.Contains(err.Error(), "Büro (weather.buero)") || !strings.Contains(err.Error(), "Forecast Home (weather.forecast_home)") {
		t.Errorf("several: %v", err)
	}
	out, err := call(t, w, map[string]any{"weather": "büro"})
	if err != nil {
		t.Fatal(err)
	}
	mustContain(t, out, "Wetter: Büro", "sonnig, 1 bis 7 °C")
	_, err = call(t, w, map[string]any{"weather": "Garten"})
	if err == nil || !strings.Contains(err.Error(), `"Garten"`) || !strings.Contains(err.Error(), "weather.buero") {
		t.Errorf("unknown name: %v", err)
	}
}

// WT-07: days that cannot be read are refused before Home Assistant is
// asked.
func TestWT07_DaysThatCannotBeReadAreRefused(t *testing.T) {
	f := &fakeHA{entities: []Entity{home}}
	w, _ := f.tool(t)
	_, err := call(t, w, map[string]any{"from": "irgendwann"})
	if err == nil || !strings.Contains(err.Error(), `"irgendwann"`) {
		t.Errorf("unreadable day: %v", err)
	}
	_, err = call(t, w, map[string]any{"from": "montag", "to": "heute"})
	if err == nil || !strings.Contains(err.Error(), `"heute"`) || !strings.Contains(err.Error(), `"montag"`) {
		t.Errorf("to before from: %v", err)
	}
	raw := json.RawMessage(`{"from": 3}`)
	if _, err = w.run(context.Background(), tools.Invocation{Args: raw}); err == nil || !strings.Contains(err.Error(), `{"from": 3}`) {
		t.Errorf("bad arguments: %v", err)
	}
	if len(f.asked) != 0 {
		t.Errorf("Home Assistant was asked: %v", f.asked)
	}
}

// WT-08: Home Assistant's errors name the entity and the form.
func TestWT08_HomeAssistantsErrorsNameTheEntityAndTheForm(t *testing.T) {
	gone := home
	gone.State = "unavailable"
	f := &fakeHA{entities: []Entity{gone}}
	w, _ := f.tool(t)
	_, err := call(t, w, nil)
	if err == nil || !strings.Contains(err.Error(), "weather.forecast_home") || !strings.Contains(err.Error(), "unavailable") {
		t.Errorf("unavailable: %v", err)
	}

	none := home
	none.Features = 0
	f = &fakeHA{entities: []Entity{none}}
	w, _ = f.tool(t)
	_, err = call(t, w, nil)
	if err == nil || !strings.Contains(err.Error(), "daily, twice_daily") {
		t.Errorf("no forecast offered: %v", err)
	}

	f = &fakeHA{entities: []Entity{home}, err: errors.New("home_assistant_error: Weather service unreachable")}
	w, _ = f.tool(t)
	_, err = call(t, w, nil)
	if err == nil || !strings.Contains(err.Error(), "weather.forecast_home") || !strings.Contains(err.Error(), "(daily)") || !strings.Contains(err.Error(), "Weather service unreachable") {
		t.Errorf("refused: %v", err)
	}
}

// WT-09: an entry without a readable datetime is left out with a trace; an
// answer of another shape is an error naming its start.
func TestWT09_AnEntryThatCannotBeReadIsLeftOutWithATrace(t *testing.T) {
	f := &fakeHA{entities: []Entity{home}, answer: map[string]string{Daily: `{"weather.forecast_home":{"forecast":[
	 {"condition":"sunny","datetime":"6. Dezember","temperature":4},
	 {"condition":"rainy","datetime":"2026-12-06T11:00:00+00:00","temperature":5,"templow":2}]}}`}}
	w, lines := f.tool(t)
	out, err := call(t, w, map[string]any{"from": "morgen"})
	if err != nil {
		t.Fatal(err)
	}
	mustContain(t, out, "Sonntag, 6. Dezember 2026 (morgen): Regen, 2 bis 5 °C")
	if lines.Line("forecast entry left out", "weather.forecast_home", "6. Dezember") == "" {
		t.Errorf("no trace of the entry left out:\n%s", lines)
	}

	for name, answer := range map[string]string{
		"no JSON":         `<html>`,
		"another entity":  `{"weather.other":{"forecast":[]}}`,
		"no entry left":   `{"weather.forecast_home":{"forecast":[{"datetime":"bald"}]}}`,
		"forecast a text": `{"weather.forecast_home":{"forecast":"none"}}`,
	} {
		f = &fakeHA{entities: []Entity{home}, answer: map[string]string{Daily: answer}}
		w, _ = f.tool(t)
		_, err = call(t, w, nil)
		if err == nil || !strings.Contains(err.Error(), "weather.forecast_home") || !strings.Contains(err.Error(), answer[:6]) {
			t.Errorf("%s: %v", name, err)
		}
	}
}
