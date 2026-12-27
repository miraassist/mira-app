// Package weather is the skill wetter's tool weather_forecast
// (docs/spec/weather.md): Home Assistant's forecast of an exposed weather
// entity, read with weather.get_forecasts and written per day with its date,
// or hour by hour, grouped. The code picks the entity, the days, the units
// and what is worth saying; the model only answers.
package weather

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"log/slog"
	"math"
	"sort"
	"strconv"
	"strings"
	"time"

	"github.com/miraassist/mira-app/internal/clock"
	"github.com/miraassist/mira-app/internal/i18n"
	"github.com/miraassist/mira-app/internal/tools"
	"github.com/miraassist/mira-app/internal/when"
)

// Skill is the skill the tool comes with; ToolName its name.
const (
	Skill    = "wetter"
	ToolName = "weather_forecast"
)

// The forms of Home Assistant's forecast and the features that offer them.
const (
	Daily      = "daily"
	Hourly     = "hourly"
	TwiceDaily = "twice_daily"

	featureDaily      = 1
	featureHourly     = 2
	featureTwiceDaily = 4
)

// maxHourlyDays bounds an hourly answer: at most 48 hours.
const maxHourlyDays = 2

// notableKmh is the wind from which it is said (gusts, else the wind).
const notableKmh = 50.0

// Entity is an exposed weather entity as its state says it.
type Entity struct {
	ID, Name, State string
	// Features are its supported_features; Attributes the rest of its state.
	Features   int
	Attributes map[string]any
}

// Options are what the tool needs of Home Assistant and the house.
type Options struct {
	Lang     i18n.Lang
	Clock    clock.Clock
	Location *time.Location
	Logger   *slog.Logger
	// Entities are the weather entities exposed to Assist.
	Entities func(ctx context.Context) ([]Entity, error)
	// Forecast calls weather.get_forecasts for one entity and form and
	// returns Home Assistant's response as it is.
	Forecast func(ctx context.Context, entity, form string) (json.RawMessage, error)
}

// Weather is the tool.
type Weather struct{ opts Options }

// New makes the tool; a nil clock is the real one, a nil location the
// local time zone.
func New(opts Options) *Weather {
	opts.Clock = clock.Or(opts.Clock)
	if opts.Location == nil {
		opts.Location = time.Local
	}
	if opts.Logger == nil {
		opts.Logger = slog.Default()
	}
	return &Weather{opts: opts}
}

func (w *Weather) lang(ctx context.Context) i18n.Lang {
	if l, ok := i18n.FromContext(ctx); ok {
		return l
	}
	return w.opts.Lang
}

// Tool is weather_forecast: it only reads, and comes with the skill wetter.
// Its texts follow the turn's language (docs/spec/i18n.md, step 5).
func (w *Weather) Tool() tools.InternalTool {
	describe := func(l i18n.Lang) string { return i18n.Pick(catalog, l).desc }
	schema := func(l i18n.Lang) string {
		tx := i18n.Pick(catalog, l)
		return fmt.Sprintf(`{"type":"object","properties":{"from":{"type":"string","description":%q},"to":{"type":"string","description":%q},"hourly":{"type":"boolean","description":%q},"weather":{"type":"string","description":%q},"uv":{"type":"boolean","description":%q}}}`,
			tx.pFrom, tx.pTo, tx.pHourly, tx.pWeather, tx.pUV)
	}
	return tools.InternalTool{
		Name: ToolName, Description: describe(w.opts.Lang), Skill: Skill, ReadOnly: true,
		DescribeIn: describe, Schema: schema(w.opts.Lang), SchemaIn: schema,
		Run: w.run,
	}
}

// entry is one entry of a forecast; a value Home Assistant leaves out is nil.
type entry struct {
	Datetime      string   `json:"datetime"`
	Condition     string   `json:"condition"`
	Temperature   *float64 `json:"temperature"`
	TempLow       *float64 `json:"templow"`
	Precipitation *float64 `json:"precipitation"`
	Probability   *float64 `json:"precipitation_probability"`
	WindSpeed     *float64 `json:"wind_speed"`
	WindGust      *float64 `json:"wind_gust_speed"`
	IsDaytime     *bool    `json:"is_daytime"`
	UV            *float64 `json:"uv_index"`

	at time.Time
}

func (w *Weather) run(ctx context.Context, inv tools.Invocation) (string, error) {
	l := w.lang(ctx)
	tx := i18n.Pick(catalog, l)
	var in struct {
		From    string `json:"from"`
		To      string `json:"to"`
		Hourly  bool   `json:"hourly"`
		Weather string `json:"weather"`
		UV      bool   `json:"uv"`
	}
	if len(inv.Args) > 0 {
		if err := json.Unmarshal(inv.Args, &in); err != nil {
			return "", fmt.Errorf(tx.badArgs, err, cut(string(inv.Args)))
		}
	}
	now := w.opts.Clock.Now().In(w.opts.Location)
	from, to, err := w.days(l, in.From, in.To, now)
	if err != nil {
		return "", err
	}
	span := int(dayIndex(to)-dayIndex(from)) + 1
	if in.Hourly && span > maxHourlyDays {
		return "", fmt.Errorf(tx.tooManyHours, in.From, in.To, maxHourlyDays)
	}
	ent, err := w.entity(ctx, l, in.Weather)
	if err != nil {
		return "", err
	}
	form, err := formFor(ent, in.Hourly)
	if err != nil {
		return "", fmt.Errorf(tx.noForm, ent.ID, err.Error())
	}
	raw, err := w.opts.Forecast(ctx, ent.ID, form)
	if err != nil {
		return "", fmt.Errorf(tx.refused, ent.ID, form, err)
	}
	entries, err := w.parse(ent.ID, form, raw)
	if err != nil {
		return "", fmt.Errorf(tx.badAnswer, ent.ID, form, err)
	}
	if len(entries) == 0 {
		return "", fmt.Errorf(tx.empty, ent.ID, form, cut(string(raw)))
	}
	u := unitsOf(ent)
	if !u.windKnown && u.wind != "" {
		w.opts.Logger.Warn("weather: wind left out, its unit is unknown", "entity", ent.ID, "unit", u.wind)
	}
	r := render{l: l, tx: tx, u: u, now: now, loc: w.opts.Location, uv: in.UV}
	var b strings.Builder
	name := ent.Name
	if name == "" {
		name = ent.ID
	}
	fmt.Fprintf(&b, tx.head, name)
	if !from.After(startOfDay(now)) && !to.Before(startOfDay(now)) {
		b.WriteString(r.nowLine(ent))
	}
	var missing []time.Time
	for d := from; !d.After(to); d = d.AddDate(0, 0, 1) {
		var day []entry
		for _, e := range entries {
			if sameDay(e.at, d) {
				day = append(day, e)
			}
		}
		if form == Hourly {
			day = hoursFrom(day, now)
		}
		if len(day) == 0 {
			missing = append(missing, d)
			continue
		}
		switch form {
		case Daily:
			b.WriteString(r.dayLine(d, day[0]))
		case TwiceDaily:
			b.WriteString(r.twiceLine(d, day))
		case Hourly:
			b.WriteString(r.hourLines(d, day))
		}
	}
	if len(missing) > 0 {
		first, last := startOfDay(entries[0].at), startOfDay(entries[len(entries)-1].at)
		days := r.label(missing[0])
		if len(missing) > 1 {
			days = fmt.Sprintf(tx.span, r.label(missing[0]), r.label(missing[len(missing)-1]))
		}
		fmt.Fprintf(&b, tx.missing, days, i18n.FormatDate(l, first), i18n.FormatDate(l, last))
	}
	return strings.TrimRight(b.String(), "\n"), nil
}

// days reads from and to; without from it is today, without to from.
func (w *Weather) days(l i18n.Lang, fromExpr, toExpr string, now time.Time) (time.Time, time.Time, error) {
	tx := i18n.Pick(catalog, l)
	if strings.TrimSpace(fromExpr) == "" {
		fromExpr = "+0"
	}
	from, err := when.Day(fromExpr, now, w.opts.Location)
	if err != nil {
		return time.Time{}, time.Time{}, wrapDay(l, err)
	}
	to := from
	if strings.TrimSpace(toExpr) != "" {
		if to, err = when.Day(toExpr, now, w.opts.Location); err != nil {
			return time.Time{}, time.Time{}, wrapDay(l, err)
		}
	}
	if to.Before(from) {
		return time.Time{}, time.Time{}, fmt.Errorf(tx.toBeforeFrom, toExpr, fromExpr)
	}
	return from, to, nil
}

func wrapDay(l i18n.Lang, err error) error {
	var we *when.Error
	if errors.As(err, &we) {
		return fmt.Errorf("%s: %s", ToolName, we.Message(l))
	}
	return err
}

// entity picks the weather: the only exposed one, or the one named.
func (w *Weather) entity(ctx context.Context, l i18n.Lang, named string) (Entity, error) {
	tx := i18n.Pick(catalog, l)
	all, err := w.opts.Entities(ctx)
	if err != nil {
		return Entity{}, fmt.Errorf(tx.noStates, err)
	}
	if len(all) == 0 {
		return Entity{}, errors.New(tx.noneExposed)
	}
	sort.Slice(all, func(i, j int) bool { return all[i].ID < all[j].ID })
	named = strings.TrimSpace(named)
	var pick *Entity
	switch {
	case named != "":
		for i := range all {
			if strings.EqualFold(all[i].ID, named) || strings.EqualFold(all[i].Name, named) {
				pick = &all[i]
				break
			}
		}
	case len(all) == 1:
		pick = &all[0]
	}
	if pick == nil {
		names := make([]string, len(all))
		for i, e := range all {
			names[i] = fmt.Sprintf("%s (%s)", e.Name, e.ID)
		}
		if named != "" {
			return Entity{}, fmt.Errorf(tx.notFound, named, strings.Join(names, ", "))
		}
		return Entity{}, fmt.Errorf(tx.several, strings.Join(names, ", "))
	}
	if pick.State == "unavailable" || pick.State == "unknown" {
		return Entity{}, fmt.Errorf(tx.unavailable, pick.ID, pick.State)
	}
	return *pick, nil
}

// formFor is the form of decision 5: hourly for hours; daily for days, else
// twice_daily.
func formFor(e Entity, hourly bool) (string, error) {
	switch {
	case hourly && e.Features&featureHourly != 0:
		return Hourly, nil
	case hourly:
		return "", errors.New(Hourly)
	case e.Features&featureDaily != 0:
		return Daily, nil
	case e.Features&featureTwiceDaily != 0:
		return TwiceDaily, nil
	}
	return "", errors.New(Daily + ", " + TwiceDaily)
}

// parse reads Home Assistant's response: the entity's forecast, sorted by
// time. An entry without a readable datetime is left out with a log line.
func (w *Weather) parse(entity, form string, raw json.RawMessage) ([]entry, error) {
	var resp map[string]struct {
		Forecast []json.RawMessage `json:"forecast"`
	}
	if err := json.Unmarshal(raw, &resp); err != nil {
		return nil, fmt.Errorf("%w: %s", err, cut(string(raw)))
	}
	got, ok := resp[entity]
	if !ok {
		return nil, fmt.Errorf("no forecast of %s in %s", entity, cut(string(raw)))
	}
	var out []entry
	for _, r := range got.Forecast {
		var e entry
		err := json.Unmarshal(r, &e)
		if err == nil {
			e.at, err = time.Parse(time.RFC3339, e.Datetime)
		}
		if err != nil {
			w.opts.Logger.Warn("weather: forecast entry left out", "entity", entity, "form", form,
				"err", err, "entry", cut(string(r)))
			continue
		}
		e.at = e.at.In(w.opts.Location)
		out = append(out, e)
	}
	sort.SliceStable(out, func(i, j int) bool { return out[i].at.Before(out[j].at) })
	return out, nil
}

// hoursFrom drops the hours that are over: an hour counts while it lasts.
func hoursFrom(day []entry, now time.Time) []entry {
	var out []entry
	for _, e := range day {
		if e.at.Add(time.Hour).After(now) {
			out = append(out, e)
		}
	}
	return out
}

// units are the entity's units; windKnown: its wind unit can be compared
// with notableKmh.
type units struct {
	temp, precip, wind string
	windKmh            float64
	windKnown          bool
}

var kmhPer = map[string]float64{"km/h": 1, "m/s": 3.6, "mph": 1.609344, "kn": 1.852, "ft/s": 1.09728}

func unitsOf(e Entity) units {
	str := func(k string) string { s, _ := e.Attributes[k].(string); return s }
	u := units{temp: str("temperature_unit"), precip: str("precipitation_unit"), wind: str("wind_speed_unit")}
	u.windKmh, u.windKnown = kmhPer[u.wind]
	return u
}

type render struct {
	l   i18n.Lang
	tx  texts
	u   units
	now time.Time
	loc *time.Location
	// uv: the UV index was asked for (docs/spec/weather.md, decision 8).
	uv bool
}

// label is a day with its weekday and date, and today or tomorrow.
func (r render) label(d time.Time) string {
	s := i18n.FormatDate(r.l, d)
	switch dayIndex(d) - dayIndex(r.now) {
	case 0:
		s += " (" + r.tx.today + ")"
	case 1:
		s += " (" + r.tx.tomorrow + ")"
	}
	return s
}

func (r render) nowLine(e Entity) string {
	parts := []string{r.condition(e.State)}
	if t, ok := e.Attributes["temperature"].(float64); ok {
		parts = append(parts, r.temp(t))
	}
	if v, ok := e.Attributes["uv_index"].(float64); ok && r.uv {
		parts = append(parts, fmt.Sprintf(r.tx.uvNow, uvIndex(v), r.uvLevel(uvIndex(v))))
	}
	return fmt.Sprintf(r.tx.now, strings.Join(parts, ", "))
}

func (r render) dayLine(d time.Time, e entry) string {
	return r.label(d) + ": " + strings.Join(r.values(e, true), ", ") + "\n"
}

// twiceLine is a date of twice_daily: its day and its night.
func (r render) twiceLine(d time.Time, day []entry) string {
	var parts []string
	for _, e := range day {
		which := r.tx.daytime
		if e.IsDaytime != nil && !*e.IsDaytime {
			which = r.tx.night
		}
		parts = append(parts, which+" "+strings.Join(r.values(e, true), ", "))
	}
	return r.label(d) + ": " + strings.Join(parts, "; ") + "\n"
}

// values are an entry's condition, temperatures, precipitation and notable
// wind, those it has.
func (r render) values(e entry, withLow bool) []string {
	parts := []string{r.condition(e.Condition)}
	switch {
	case withLow && e.TempLow != nil && e.Temperature != nil:
		parts = append(parts, fmt.Sprintf(r.tx.fromTo, num(r.l, *e.TempLow, 0), r.temp(*e.Temperature)))
	case e.Temperature != nil:
		parts = append(parts, r.temp(*e.Temperature))
	}
	if e.Precipitation != nil && *e.Precipitation > 0 {
		parts = append(parts, fmt.Sprintf(r.tx.precip, r.precip(*e.Precipitation)))
	}
	if e.Probability != nil {
		parts = append(parts, fmt.Sprintf(r.tx.prob, num(r.l, *e.Probability, 0)))
	}
	if s := r.wind(e.WindGust, e.WindSpeed); s != "" {
		parts = append(parts, s)
	}
	if r.uv && (e.IsDaytime == nil || *e.IsDaytime) { // a night has none to say
		parts = append(parts, r.uvDay(e.UV))
	}
	return parts
}

// uvProtect is the rounded UV index from which the WHO advises protection.
const uvProtect = 3

// uvIndex is a UV index as it is said: rounded, and only the rounded one
// counts for its level.
func uvIndex(v float64) int { return int(math.Round(v)) }

// uvLevel is the WHO's level of a rounded UV index.
func (r render) uvLevel(v int) string {
	switch {
	case v < uvProtect:
		return r.tx.uvLow
	case v < 6:
		return r.tx.uvModerate
	case v < 8:
		return r.tx.uvHigh
	case v < 11:
		return r.tx.uvVeryHigh
	}
	return r.tx.uvExtreme
}

// uvMax is the highest UV index with its level.
func (r render) uvMax(v int) string { return fmt.Sprintf(r.tx.uvMax, v, r.uvLevel(v)) }

// uvDay is a day's highest UV index and whether it needs protection.
func (r render) uvDay(v *float64) string {
	switch {
	case v == nil:
		return r.tx.uvMissing
	case uvIndex(*v) < uvProtect:
		return r.uvMax(uvIndex(*v)) + ", " + r.tx.uvNoNeed
	}
	return r.uvMax(uvIndex(*v)) + ", " + r.tx.uvNeed
}

// uvHours is the highest UV index of a day's hours and from when until when
// it needs protection: from the first to the last hour that does.
func (r render) uvHours(day []entry) string {
	var top *float64
	var first, last time.Time
	for _, e := range day {
		top = maxOf(top, e.UV)
		if e.UV != nil && uvIndex(*e.UV) >= uvProtect {
			if first.IsZero() {
				first = e.at
			}
			last = e.at.Add(time.Hour)
		}
	}
	if first.IsZero() {
		return r.uvDay(top)
	}
	return r.uvMax(uvIndex(*top)) + ", " + fmt.Sprintf(r.tx.uvNeedHours, r.hour(first, false), r.hour(last, true))
}

// hourLines groups the hours of a day with the same condition.
func (r render) hourLines(d time.Time, day []entry) string {
	var b strings.Builder
	b.WriteString(r.label(d) + ":\n")
	for i := 0; i < len(day); {
		j := i + 1
		for j < len(day) && day[j].Condition == day[i].Condition {
			j++
		}
		b.WriteString("- " + r.group(day[i:j]) + "\n")
		i = j
	}
	if r.uv {
		b.WriteString("- " + r.uvHours(day) + "\n")
	}
	return b.String()
}

func (r render) group(g []entry) string {
	start, end := g[0].at, g[len(g)-1].at.Add(time.Hour)
	parts := []string{r.condition(g[0].Condition)}
	lo, hi, haveT := math.Inf(1), math.Inf(-1), false
	var precip, prob, gust, wind *float64
	for _, e := range g {
		if e.Temperature != nil {
			lo, hi, haveT = math.Min(lo, *e.Temperature), math.Max(hi, *e.Temperature), true
		}
		precip = sum(precip, e.Precipitation)
		prob, gust, wind = maxOf(prob, e.Probability), maxOf(gust, e.WindGust), maxOf(wind, e.WindSpeed)
	}
	if haveT {
		if num(r.l, lo, 0) == num(r.l, hi, 0) {
			parts = append(parts, r.temp(hi))
		} else {
			parts = append(parts, fmt.Sprintf(r.tx.fromTo, num(r.l, lo, 0), r.temp(hi)))
		}
	}
	if precip != nil && *precip > 0 {
		parts = append(parts, fmt.Sprintf(r.tx.precip, r.precip(*precip)))
	}
	if prob != nil {
		parts = append(parts, fmt.Sprintf(r.tx.probUpTo, num(r.l, *prob, 0)))
	}
	if s := r.wind(gust, wind); s != "" {
		parts = append(parts, s)
	}
	return fmt.Sprintf(r.tx.hours, r.hour(start, false), r.hour(end, true), strings.Join(parts, ", "))
}

// hour is an hour in the language's form; the end of a day is 24.
func (r render) hour(t time.Time, end bool) string {
	if end && t.Hour() == 0 && t.Minute() == 0 {
		return strings.Replace(t.Format(r.tx.hourLayout), "00", "24", 1)
	}
	return t.Format(r.tx.hourLayout)
}

func sum(a, b *float64) *float64 {
	switch {
	case b == nil:
		return a
	case a == nil:
		v := *b
		return &v
	}
	v := *a + *b
	return &v
}

func maxOf(a, b *float64) *float64 {
	if b == nil || (a != nil && *a >= *b) {
		return a
	}
	v := *b
	return &v
}

// wind is the gusts, else the wind, when notable; "" otherwise or when the
// unit is unknown.
func (r render) wind(gust, speed *float64) string {
	if !r.u.windKnown {
		return ""
	}
	if gust != nil && *gust*r.u.windKmh >= notableKmh {
		return fmt.Sprintf(r.tx.gusts, num(r.l, *gust, 0), r.u.wind)
	}
	if speed != nil && *speed*r.u.windKmh >= notableKmh {
		return fmt.Sprintf(r.tx.wind, num(r.l, *speed, 0), r.u.wind)
	}
	return ""
}

func (r render) temp(v float64) string { return strings.TrimSpace(num(r.l, v, 0) + " " + r.u.temp) }

func (r render) precip(v float64) string {
	digits := 1
	if r.u.precip == "in" {
		digits = 2
	}
	return strings.TrimSpace(num(r.l, v, digits) + " " + r.u.precip)
}

// condition is Home Assistant's condition in words; one Mira does not know
// is written as it comes.
func (r render) condition(c string) string {
	if s, ok := i18n.Pick(conditions, r.l)[c]; ok {
		return s
	}
	return c
}

// num writes a number with its digits, with the language's decimal mark;
// -0 is 0.
func num(l i18n.Lang, v float64, digits int) string {
	p := math.Pow(10, float64(digits))
	v = math.Round(v*p) / p
	if v == 0 {
		v = 0
	}
	s := strconv.FormatFloat(v, 'f', digits, 64)
	if l != i18n.EN { // the decimal comma, as for every language but English
		s = strings.Replace(s, ".", ",", 1)
	}
	return s
}

func startOfDay(t time.Time) time.Time {
	y, m, d := t.Date()
	return time.Date(y, m, d, 0, 0, 0, 0, t.Location())
}

func sameDay(a, b time.Time) bool {
	y1, m1, d1 := a.Date()
	y2, m2, d2 := b.Date()
	return y1 == y2 && m1 == m2 && d1 == d2
}

// dayIndex counts days, for differences that ignore the clock change.
func dayIndex(t time.Time) int64 {
	y, m, d := t.Date()
	return time.Date(y, m, d, 0, 0, 0, 0, time.UTC).Unix() / 86400
}

// cut is the start of a text for an error or a log line.
func cut(s string) string {
	const max = 200
	if r := []rune(s); len(r) > max {
		return string(r[:max]) + "…"
	}
	return s
}
