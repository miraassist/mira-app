// Package calendar lets Mira read and change Home Assistant's calendars
// (docs/spec/calendar.md): the tool calendar_events, which shows events the
// way Mira decides (package timeline), the checks for the skills termin and
// termin_absagen, and the building block calendar.delete, for which Home
// Assistant has no action.
package calendar

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"log/slog"
	"net/http"
	"net/url"
	"slices"
	"strings"
	"sync"
	"time"

	"github.com/miraassist/mira-app/internal/i18n"
	"github.com/miraassist/mira-app/internal/store"
	"github.com/miraassist/mira-app/internal/threads"
	"github.com/miraassist/mira-app/internal/timeline"
	"github.com/miraassist/mira-app/internal/tools"
)

const ToolEvents = "calendar_events"

// Info is a calendar Mira may see: exposed to Assist.
type Info struct {
	Entity, Name string
	// Writable calendars take new events; Deletable ones let events go.
	Writable, Deletable bool
}

// Event is one event as Home Assistant's REST API returns it.
type Event struct {
	Start, End   time.Time
	AllDay       bool
	Summary      string
	Description  string
	Location     string
	UID          string
	RecurrenceID string
	Recurring    bool
}

type Options struct {
	// HAURL and Token reach Home Assistant's REST API.
	HAURL, Token string
	HTTP         *http.Client
	// Calendars lists the exposed calendars.
	Calendars func(ctx context.Context) ([]Info, error)
	// Delete removes an event (WebSocket calendar/event/delete); an empty
	// recurrenceID removes a whole series.
	Delete func(ctx context.Context, entity, uid, recurrenceID string) error
	// Act calls a Home Assistant action (calendar.create_event).
	Act func(ctx context.Context, domain, service string, data map[string]any) error
	// Owners are the persons whose own calendar this is: chosen in their
	// settings, else named like them (docs/spec/personal-calendars.md);
	// none, one or several.
	Owners func(ctx context.Context, cal Info) []string
	// PersonNamed is the person a name stands for (their login, name or
	// key), "" for none: for the parcels' calendars "Pakete <login>"
	// (docs/spec/day-overview.md, decision 2).
	PersonNamed func(ctx context.Context, name string) string
	Lang        i18n.Lang
	Location    *time.Location
	Clock       func() time.Time
	Logger      *slog.Logger
}

type Calendar struct {
	opts Options
	log  *slog.Logger

	mu     sync.Mutex
	next   int
	labels map[string]ref
	order  []string
}

// ref is what a label stands for; the model sees only the label.
type ref struct {
	Entity, Calendar string
	Event            Event
}

// maxLabels bounds the labels kept; the oldest go first.
const maxLabels = 500

func New(opts Options) *Calendar {
	if opts.HTTP == nil {
		opts.HTTP = &http.Client{Timeout: 15 * time.Second}
	}
	if opts.Location == nil {
		opts.Location = time.Local
	}
	if opts.Clock == nil {
		opts.Clock = time.Now
	}
	if opts.Logger == nil {
		opts.Logger = slog.Default()
	}
	return &Calendar{opts: opts, log: opts.Logger.With("component", "calendar"), labels: map[string]ref{}}
}

func (c *Calendar) lang(ctx context.Context) i18n.Lang {
	if l, ok := i18n.FromContext(ctx); ok {
		return l
	}
	return c.opts.Lang
}

func (c *Calendar) texts(ctx context.Context) texts { return i18n.Pick(catalog, c.lang(ctx)) }

// Query selects events.
type Query struct {
	From, To time.Time
	// Calendar is a name or entity id; empty means all.
	Calendar string
	// Text must appear in the title (case does not matter).
	Text    string
	Details bool
	Limit   int
	// Speaker is the person who asks (their key), "" when nobody is known.
	// A person's own calendar is read only for its owners, also when it is
	// named; for nobody known only the house's are read
	// (docs/spec/personal-calendars.md, decisions 10 and 12).
	Speaker string
	// All reads every calendar: Mira's own code (a task's calendar) and a
	// run on behalf of every person (decision 12).
	All bool
}

// Render reads the events and writes them for the model, each with a label
// the other building blocks understand.
func (c *Calendar) Render(ctx context.Context, q Query) (string, error) {
	cals, err := c.pick(ctx, q.Calendar, false)
	if err != nil {
		return "", err
	}
	if !q.All {
		mine := c.notOthers(ctx, cals, q.Speaker)
		if name := strings.TrimSpace(q.Calendar); name != "" && len(mine) < len(cals) {
			// A calendar named that is another person's is not read; the
			// answer names what the asker may read (decision 10).
			return "", c.readRefusal(ctx, name, q.Speaker)
		}
		cals = mine
	}
	var entries []timeline.Entry
	for _, cal := range cals {
		events, err := c.Events(ctx, cal.Entity, q.From, q.To)
		if err != nil {
			return "", err
		}
		for _, e := range events {
			if q.Text != "" && !strings.Contains(strings.ToLower(e.Summary), strings.ToLower(q.Text)) {
				continue
			}
			entries = append(entries, timeline.Entry{Start: e.Start, End: e.End, AllDay: e.AllDay, Title: e.Summary,
				Place: e.Location, Details: e.Description, Source: cal.Name,
				Ref: ref{Entity: cal.Entity, Calendar: cal.Name, Event: e}})
		}
	}
	return timeline.Render(entries, timeline.Options{
		Lang: c.lang(ctx), Location: c.opts.Location, Now: c.opts.Clock(), Limit: q.Limit, Details: q.Details,
		Label: func(e timeline.Entry) string { return c.label(e.Ref.(ref)) },
	}), nil
}

// notOthers are the calendars without those of persons other than the
// speaker: another person's own calendar (docs/spec/personal-calendars.md),
// or "Pakete <login or name>" of another person (docs/spec/day-overview.md,
// decision 2).
func (c *Calendar) notOthers(ctx context.Context, cals []Info, speaker string) []Info {
	var out []Info
	for _, cal := range cals {
		if c.othersOnly(ctx, cal, speaker) {
			continue
		}
		if rest, ok := cutFold(strings.TrimSpace(cal.Name), parcelsPrefix); ok && c.opts.PersonNamed != nil {
			if p := c.opts.PersonNamed(ctx, rest); p != "" && p != speaker {
				continue
			}
		}
		out = append(out, cal)
	}
	return out
}

// Foreign are the names of the calendars speaker may not read: other
// persons' own and their parcels', or for nobody known every person's
// (docs/spec/personal-calendars.md, decision 14: a skill leaves them out
// of a setting's calendars). None in a run on behalf of every person.
func (c *Calendar) Foreign(ctx context.Context, speaker string) ([]string, error) {
	if tools.EveryoneFrom(ctx) {
		return nil, nil
	}
	all, err := c.opts.Calendars(ctx)
	if err != nil {
		return nil, err
	}
	mine := c.notOthers(ctx, all, speaker)
	var out []string
	for _, cal := range all {
		if !slices.ContainsFunc(mine, func(m Info) bool { return m.Entity == cal.Entity }) {
			out = append(out, cal.Name)
		}
	}
	return out, nil
}

// readRefusal answers a calendar named that the asker may not read, with
// the calendars they may read and nothing of the refused one.
func (c *Calendar) readRefusal(ctx context.Context, name, speaker string) error {
	t := c.texts(ctx)
	all, err := c.opts.Calendars(ctx)
	if err != nil {
		return err
	}
	may := infoNames(c.notOthers(ctx, all, speaker))
	if may == "" {
		return &Refusal{fmt.Sprintf(t.readNotThatNone, name)}
	}
	return &Refusal{fmt.Sprintf(t.readNotThat, name, may)}
}

// owners are the persons whose own calendar cal is.
func (c *Calendar) owners(ctx context.Context, cal Info) []string {
	if c.opts.Owners == nil {
		return nil
	}
	return c.opts.Owners(ctx, cal)
}

// othersOnly: cal is own calendar of persons, and person is none of them.
func (c *Calendar) othersOnly(ctx context.Context, cal Info, person string) bool {
	o := c.owners(ctx, cal)
	return len(o) > 0 && !slices.Contains(o, person)
}

// mine: cal is one of person's own calendars.
func (c *Calendar) mine(ctx context.Context, cal Info, person string) bool {
	return person != "" && slices.Contains(c.owners(ctx, cal), person)
}

// parcelsPrefix begins the parcels' calendars: "Pakete" of the house,
// "Pakete <login>" of a person (the skill pakete).
const parcelsPrefix = "Pakete "

// cutFold is strings.CutPrefix, case aside.
func cutFold(s, prefix string) (string, bool) {
	if len(s) < len(prefix) || !strings.EqualFold(s[:len(prefix)], prefix) {
		return "", false
	}
	return s[len(prefix):], true
}

// label hands out the next short label for an event.
func (c *Calendar) label(r ref) string {
	c.mu.Lock()
	defer c.mu.Unlock()
	c.next++
	l := fmt.Sprintf("t%d", c.next)
	c.labels[l] = r
	c.order = append(c.order, l)
	if len(c.order) > maxLabels {
		delete(c.labels, c.order[0])
		c.order = c.order[1:]
	}
	return l
}

func (c *Calendar) lookup(label string) (ref, bool) {
	c.mu.Lock()
	defer c.mu.Unlock()
	r, ok := c.labels[strings.TrimSpace(label)]
	return r, ok
}

// pick returns the calendars a name means: one by name or id, else all;
// writable only when asked.
func (c *Calendar) pick(ctx context.Context, name string, writable bool) ([]Info, error) {
	all, err := c.opts.Calendars(ctx)
	if err != nil {
		return nil, err
	}
	var out []Info
	for _, cal := range all {
		if writable && !cal.Writable {
			continue
		}
		if name == "" || strings.EqualFold(cal.Entity, name) || strings.EqualFold(cal.Name, name) {
			out = append(out, cal)
		}
	}
	if len(out) == 0 {
		var names []string
		for _, cal := range all {
			if !writable || cal.Writable {
				names = append(names, cal.Name)
			}
		}
		t := c.texts(ctx)
		if len(names) == 0 {
			return nil, errors.New(t.noCalendars)
		}
		return nil, fmt.Errorf(t.unknownCalendar, name, strings.Join(names, ", "))
	}
	return out, nil
}

// Events reads a calendar's events in a window over the REST API, which
// gives their ids.
func (c *Calendar) Events(ctx context.Context, entity string, from, to time.Time) ([]Event, error) {
	u := fmt.Sprintf("%s/api/calendars/%s?start=%s&end=%s", strings.TrimRight(c.opts.HAURL, "/"), url.PathEscape(entity),
		url.QueryEscape(from.Format(time.RFC3339)), url.QueryEscape(to.Format(time.RFC3339)))
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, u, nil)
	if err != nil {
		return nil, err
	}
	req.Header.Set("Authorization", "Bearer "+c.opts.Token)
	resp, err := c.opts.HTTP.Do(req)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("calendar %s: HTTP %d", entity, resp.StatusCode)
	}
	var raw []struct {
		Start        when   `json:"start"`
		End          when   `json:"end"`
		Summary      string `json:"summary"`
		Description  string `json:"description"`
		Location     string `json:"location"`
		UID          string `json:"uid"`
		RecurrenceID string `json:"recurrence_id"`
		RRule        string `json:"rrule"`
	}
	if err := json.NewDecoder(resp.Body).Decode(&raw); err != nil {
		return nil, err
	}
	out := make([]Event, 0, len(raw))
	for _, r := range raw {
		start, allDay, err := r.Start.time(c.opts.Location)
		if err != nil {
			continue
		}
		end, _, _ := r.End.time(c.opts.Location)
		out = append(out, Event{Start: start, End: end, AllDay: allDay, Summary: r.Summary, Description: r.Description,
			Location: r.Location, UID: r.UID, RecurrenceID: r.RecurrenceID, Recurring: r.RRule != "" || r.RecurrenceID != ""})
	}
	return out, nil
}

// when is HA's {"dateTime": …} or {"date": …}.
type when struct {
	DateTime string `json:"dateTime"`
	Date     string `json:"date"`
}

func (w when) time(loc *time.Location) (time.Time, bool, error) {
	if w.DateTime != "" {
		t, err := time.Parse(time.RFC3339, w.DateTime)
		return t, false, err
	}
	t, err := time.ParseInLocation("2006-01-02", w.Date, loc)
	return t, true, err
}

// Tool is calendar_events. It only reads.
// Its texts follow the turn's language (docs/spec/i18n.md, step 5).
func (c *Calendar) Tool(lang i18n.Lang) tools.InternalTool {
	describe := func(l i18n.Lang) string { return i18n.Pick(catalog, l).toolDesc }
	schema := func(l i18n.Lang) string {
		t := i18n.Pick(catalog, l)
		return fmt.Sprintf(`{"type":"object","properties":{"from":{"type":"string","description":%q},"to":{"type":"string","description":%q},"calendar":{"type":"string","description":%q},"query":{"type":"string","description":%q},"details":{"type":"boolean","description":%q}}}`,
			t.fromDesc, t.toDesc, t.calendarDesc, t.queryDesc, t.detailsDesc)
	}
	return tools.InternalTool{
		Name: ToolEvents, Personal: true, Description: describe(lang), ReadOnly: true,
		Schema: schema(lang), DescribeIn: describe, SchemaIn: schema,
		// An entry can be anybody's: an invitation, a subscribed calendar
		// (docs/spec/calendar.md, decision 7).
		ThirdParty: true,
		Run: func(ctx context.Context, inv tools.Invocation) (string, error) {
			var a struct {
				From, To, Calendar, Query string
				Details                   bool
			}
			if err := tools.ParseArgs(inv, &a); err != nil {
				return "", err
			}
			from, to, err := c.window(a.From, a.To)
			if err != nil {
				return "", err
			}
			return c.Render(ctx, Query{From: from, To: to, Calendar: a.Calendar, Text: a.Query, Details: a.Details,
				Speaker: inv.Person, All: tools.EveryoneFrom(ctx)})
		},
	}
}

// window reads from and to: a day (2026-10-20) or a time (2026-10-20
// 15:00); default from the start of today, for 7 days. A day as "to" counts
// whole.
func (c *Calendar) window(fromS, toS string) (time.Time, time.Time, error) {
	now := c.opts.Clock().In(c.opts.Location)
	y, m, d := now.Date()
	from := time.Date(y, m, d, 0, 0, 0, 0, c.opts.Location)
	if fromS != "" {
		t, _, err := parseWhen(fromS, c.opts.Location)
		if err != nil {
			return time.Time{}, time.Time{}, err
		}
		from = t
	}
	to := from.AddDate(0, 0, 7)
	if toS != "" {
		t, day, err := parseWhen(toS, c.opts.Location)
		if err != nil {
			return time.Time{}, time.Time{}, err
		}
		if day {
			t = t.AddDate(0, 0, 1)
		}
		to = t
	}
	if !to.After(from) {
		return time.Time{}, time.Time{}, errors.New("to must be after from")
	}
	return from, to, nil
}

func parseWhen(s string, loc *time.Location) (time.Time, bool, error) {
	s = strings.TrimSpace(strings.Replace(s, "T", " ", 1))
	for _, layout := range []string{"2006-01-02 15:04:05", "2006-01-02 15:04"} {
		if t, err := time.ParseInLocation(layout, s, loc); err == nil {
			return t, false, nil
		}
	}
	t, err := time.ParseInLocation("2006-01-02", s, loc)
	if err != nil {
		return time.Time{}, false, fmt.Errorf("%q is no date like 2026-10-20 or 2026-10-20 15:00", s)
	}
	return t, true, nil
}

// CheckWritable is the check "calendar_writable": a writable calendar by
// name or id, completed to its entity id.
func (c *Calendar) CheckWritable(ctx context.Context, value string) (string, error) {
	value = strings.TrimSpace(value)
	// With a person, the one rule of the building block: the named one if
	// theirs or the house's, else their own, else the only free one
	// (docs/spec/calendar.md, Adding).
	if person := tools.PersonFrom(ctx); person != "" {
		cal, err := c.calendarFor(ctx, NewEvent{Calendar: value, Person: person})
		if err != nil {
			return "", err
		}
		return cal.Entity, nil
	}
	if IsDefault(value) {
		value = "" // the only writable one, or ask which
	}
	cals, err := c.pick(ctx, value, true)
	if err != nil {
		return "", err
	}
	if !tools.EveryoneFrom(ctx) {
		// Nobody known: a person's own calendar is not theirs to write
		// (docs/spec/personal-calendars.md, decision 11).
		mine := c.notOthers(ctx, cals, "")
		if value != "" && len(mine) == 0 {
			return "", c.readRefusal(ctx, value, "")
		}
		cals = mine
		if len(cals) == 0 {
			return "", errors.New(c.texts(ctx).noCalendars)
		}
	}
	if len(cals) != 1 {
		names := make([]string, len(cals))
		for i, cal := range cals {
			names[i] = cal.Name
		}
		return "", fmt.Errorf(c.texts(ctx).whichCalendar, strings.Join(names, ", "))
	}
	return cals[0].Entity, nil
}

// CheckEvent is the check "calendar_event": a label calendar_events gave,
// completed with what it stands for.
func (c *Calendar) CheckEvent(ctx context.Context, value string) (string, error) {
	label := strings.Fields(value + " ")[0]
	r, ok := c.lookup(label)
	if !ok {
		return "", errors.New(c.texts(ctx).unknownEvent)
	}
	return label + " (" + c.describe(ctx, r) + ")", nil
}

func (c *Calendar) describe(ctx context.Context, r ref) string {
	l := c.lang(ctx)
	start := r.Event.Start.In(c.opts.Location)
	when := i18n.FormatDate(l, start)
	if !r.Event.AllDay {
		when += " " + start.Format("15:04")
	}
	return fmt.Sprintf("%s, %s, %s", r.Event.Summary, when, r.Calendar)
}

// Delete is the building block "calendar.delete": the field "event" holds
// a label; the user's yes is asked first. A series loses only this event,
// unless the field "all" says so.
func (c *Calendar) Delete() threads.Finisher { return deleteFinish{c} }

type deleteFinish struct{ c *Calendar }

func (deleteFinish) Async() bool { return false }

func (f deleteFinish) Work(ctx context.Context, th store.Thread) (threads.Result, error) {
	t := f.c.texts(ctx)
	label := strings.Fields(th.Fields["event"] + " ")[0]
	r, ok := f.c.lookup(label)
	if !ok {
		return threads.Result{Cancel: t.unknownEvent}, nil
	}
	whole := r.Event.Recurring && yes(th.Fields["all"])
	content, _ := json.Marshal(struct {
		Ref   ref
		Whole bool
	}{r, whole})
	q := t.confirmDelete
	if whole {
		q = t.confirmDeleteAll
	}
	return threads.Result{Proposal: fmt.Sprintf(q, f.c.describe(ctx, r)), Content: content}, nil
}

func (f deleteFinish) Commit(ctx context.Context, th store.Thread) (string, error) {
	var c struct {
		Ref   ref
		Whole bool
	}
	if err := json.Unmarshal(th.Content, &c); err != nil || c.Ref.Event.UID == "" {
		return "", errors.New("the thread holds no event")
	}
	rec := c.Ref.Event.RecurrenceID
	if c.Whole {
		rec = ""
	}
	if err := f.c.opts.Delete(ctx, c.Ref.Entity, c.Ref.Event.UID, rec); err != nil {
		return "", err
	}
	f.c.log.Info("event deleted", "calendar", c.Ref.Entity, "series", c.Whole)
	return fmt.Sprintf(f.c.texts(ctx).deleted, f.c.describe(ctx, c.Ref)), nil
}

// IsDefault reports the placeholder a skill uses when no calendar or list
// was named and none is known as the person's default: empty or the
// identifier "default", no word of a language (docs/spec/i18n.md, decision
// 18), so a calendar named "Standard" is chosen by its name.
func IsDefault(s string) bool {
	switch strings.ToLower(strings.TrimSpace(s)) {
	case "", "default":
		return true
	}
	return false
}

// yes reads the field all: the identifier yes (the skill's enum refuses a
// word, docs/spec/i18n.md, decision 18).
func yes(s string) bool {
	switch strings.TrimSpace(s) {
	case "yes":
		return true
	}
	return false
}

type texts struct {
	toolDesc, fromDesc, toDesc, calendarDesc, queryDesc, detailsDesc string
	noCalendars, unknownCalendar, whichCalendar, unknownEvent        string
	readNotThat, readNotThatNone                                     string
	confirmDelete, confirmDeleteAll, deleted                         string

	createNoTitle, createTooLong, createBoth, createNoDate, createEndBefore, createBadDate string
	createNoCalendar, createNotThat                                                        string
	// whichOwn: the person has several own calendars and named none
	// (docs/spec/personal-calendars.md, decision 4).
	whichOwn string
	// A conflict when adding (docs/spec/calendar.md): the calendar and the
	// events; the check that could not run (the error).
	conflict, conflictUnchecked string
}

var catalog = map[i18n.Lang]texts{
	i18n.DE: {
		toolDesc:         "Liest Termine aus den Kalendern des Hauses, knapp, nach Tag, jeder mit einer Kennung wie t3 (zum Absagen). Nenne nur Termine, die dieses Werkzeug geliefert hat.",
		fromDesc:         "Beginn: Tag (2026-10-20) oder Zeit (2026-10-20 15:00); Standard heute",
		toDesc:           "Ende: Tag (zählt ganz) oder Zeit; Standard eine Woche nach Beginn",
		calendarDesc:     "Ein Kalender (Name); leer für die Kalender des Hauses und die eigenen des Sprechers. Die eigenen Kalender einer Person werden nur für sie gelesen, auch wenn sie genannt werden; ist der Sprecher unbekannt, nur die des Hauses.",
		readNotThat:      "In den Kalender %q kann ich für diese Person nicht schauen; sag nichts über seinen Inhalt. Lesbar: %s",
		readNotThatNone:  "In den Kalender %q kann ich für diese Person nicht schauen; sag nichts über seinen Inhalt.",
		queryDesc:        "Nur Termine, deren Titel das enthält, z. B. Arzt",
		detailsDesc:      "Auch Beschreibungen (nur wenn danach gefragt wird)",
		noCalendars:      "Es gibt keinen Kalender, den ich sehen darf. In Home Assistant müssen Kalender für Assist freigegeben sein.",
		unknownCalendar:  "Kalender %q gibt es nicht. Möglich: %s",
		whichCalendar:    "Welcher Kalender? %s",
		unknownEvent:     "Diese Kennung kenne ich nicht; suche den Termin zuerst mit calendar_events.",
		confirmDelete:    "Den Termin %s absagen?",
		confirmDeleteAll: "Den Serientermin %s absagen, alle Termine der Serie?",
		deleted:          "Abgesagt: %s. Sag es dem Nutzer kurz.",

		createNoTitle:    "Der Termin braucht einen Titel.",
		createTooLong:    "%s ist länger als %d Zeichen: %q",
		createBoth:       "Entweder start (mit Uhrzeit) oder day (ganztägig), nicht beides.",
		createNoDate:     "Es fehlt start (mit Uhrzeit) oder day (ganztägig).",
		createEndBefore:  "Das Ende %s liegt nicht nach dem Beginn %s.",
		createBadDate:    "%s %q ist kein Datum wie %s.",
		createNoCalendar: "Es gibt keinen Kalender, in den ich für diese Person eintragen darf.",
		createNotThat:    "In den Kalender %q kann ich nicht eintragen. Möglich: %s",
		whichOwn:         "Noch nicht eingetragen: Die Person hat mehrere eigene Kalender: %s. Frag, in welchen; nach der Antwort biete an, ihn als ihren Standardkalender zu merken.",

		conflict:          "Noch nicht eingetragen: Zur gleichen Zeit steht im Kalender %s schon: %s. Sag das und frag, ob der Termin trotzdem eingetragen werden soll. Ja: thread_confirm. Eine andere Zeit: thread_fill. Nein: thread_cancel.",
		conflictUnchecked: "Ob zur gleichen Zeit schon etwas im Kalender steht, konnte ich nicht prüfen (%v). Sag das dazu.",
	},
	i18n.EN: {
		toolDesc:         "Reads events from the household's calendars, briefly, by day, each with a label like t3 (to cancel it). Only name events this tool returned.",
		fromDesc:         "Start: a day (2026-10-20) or a time (2026-10-20 15:00); default today",
		toDesc:           "End: a day (counts whole) or a time; default a week after the start",
		calendarDesc:     "One calendar (name); empty for the house's calendars and the speaker's own. A person's own calendars are read only for that person, also when named; with the speaker unknown, only the house's.",
		readNotThat:      "I cannot look into the calendar %q for this person; say nothing about what it holds. Readable: %s",
		readNotThatNone:  "I cannot look into the calendar %q for this person; say nothing about what it holds.",
		queryDesc:        "Only events whose title contains this, e.g. dentist",
		detailsDesc:      "Descriptions too (only when asked for)",
		noCalendars:      "There is no calendar I may see. In Home Assistant, calendars must be exposed to Assist.",
		unknownCalendar:  "There is no calendar %q. Possible: %s",
		whichCalendar:    "Which calendar? %s",
		unknownEvent:     "I do not know this label; look the event up with calendar_events first.",
		confirmDelete:    "Cancel the event %s?",
		confirmDeleteAll: "Cancel the recurring event %s, every event of the series?",
		deleted:          "Cancelled: %s. Tell the user briefly.",

		createNoTitle:    "The event needs a title.",
		createTooLong:    "%s is longer than %d characters: %q",
		createBoth:       "Either start (with a time) or day (all day), not both.",
		createNoDate:     "start (with a time) or day (all day) is missing.",
		createEndBefore:  "The end %s is not after the start %s.",
		createBadDate:    "%s %q is no date like %s.",
		createNoCalendar: "There is no calendar I may write to for this person.",
		createNotThat:    "I cannot write to the calendar %q. Possible: %s",
		whichOwn:         "Not entered yet: the person has several own calendars: %s. Ask which; after the answer offer to remember it as their default calendar.",

		conflict:          "Not entered yet: at the same time the calendar %s already has: %s. Say so and ask whether to enter the event all the same. Yes: thread_confirm. Another time: thread_fill. No: thread_cancel.",
		conflictUnchecked: "Whether something is already in the calendar at that time could not be checked (%v). Say so as well.",
	},
	i18n.IT: {
		toolDesc:         "Legge gli appuntamenti dai calendari della casa, in breve, per giorno, ognuno con un'etichetta come t3 (per disdirlo). Nomina solo appuntamenti restituiti da questo strumento.",
		fromDesc:         "Inizio: un giorno (2026-10-20) o un orario (2026-10-20 15:00); predefinito oggi",
		toDesc:           "Fine: un giorno (conta per intero) o un orario; predefinito una settimana dopo l'inizio",
		calendarDesc:     "Un calendario (nome); vuoto per i calendari della casa e quelli personali di chi parla. I calendari personali di una persona si leggono solo per lei, anche se nominati; se chi parla è sconosciuto, solo quelli della casa.",
		readNotThat:      "Non posso guardare nel calendario %q per questa persona; non dire nulla del suo contenuto. Leggibili: %s",
		readNotThatNone:  "Non posso guardare nel calendario %q per questa persona; non dire nulla del suo contenuto.",
		queryDesc:        "Solo appuntamenti il cui titolo contiene questo, ad es. dentista",
		detailsDesc:      "Anche le descrizioni (solo se richieste)",
		noCalendars:      "Non c'è nessun calendario che posso vedere. In Home Assistant i calendari devono essere esposti ad Assist.",
		unknownCalendar:  "Il calendario %q non esiste. Possibili: %s",
		whichCalendar:    "Quale calendario? %s",
		unknownEvent:     "Non conosco questa etichetta; cerca prima l'appuntamento con calendar_events.",
		confirmDelete:    "Disdire l'appuntamento %s?",
		confirmDeleteAll: "Disdire l'appuntamento ricorrente %s, tutti gli appuntamenti della serie?",
		deleted:          "Disdetto: %s. Dillo brevemente all'utente.",

		createNoTitle:    "L'appuntamento ha bisogno di un titolo.",
		createTooLong:    "%s è più lungo di %d caratteri: %q",
		createBoth:       "O start (con un orario) o day (tutto il giorno), non entrambi.",
		createNoDate:     "Manca start (con un orario) o day (tutto il giorno).",
		createEndBefore:  "La fine %s non è dopo l'inizio %s.",
		createBadDate:    "%s %q non è una data come %s.",
		createNoCalendar: "Non c'è nessun calendario in cui posso scrivere per questa persona.",
		createNotThat:    "Non posso scrivere nel calendario %q. Possibili: %s",
		whichOwn:         "Non ancora inserito: la persona ha più calendari propri: %s. Chiedi in quale; dopo la risposta offri di ricordarlo come suo calendario predefinito.",

		conflict:          "Non ancora inserito: alla stessa ora nel calendario %s c'è già: %s. Dillo e chiedi se inserire comunque l'appuntamento. Sì: thread_confirm. Un altro orario: thread_fill. No: thread_cancel.",
		conflictUnchecked: "Non ho potuto controllare se a quell'ora c'è già qualcosa nel calendario (%v). Dillo anche.",
	},
}

// DeleteCreated is the building block "calendar.delete_created", the undo
// of the skill termin (docs/spec/calendar.md): Home Assistant returns no ID
// for an event it added, so it finds the event in the calendar (entity_id)
// by its title (summary) and start (start_date_time "2006-01-02 15:04", or
// start_date for a whole day) and deletes it. Exactly one match is deleted;
// with none or several nothing is.
func (c *Calendar) DeleteCreated(ctx context.Context, data map[string]any) error {
	str := func(k string) string { s, _ := data[k].(string); return strings.TrimSpace(s) }
	entity, summary := str("entity_id"), str("summary")
	if entity == "" || summary == "" {
		return errors.New("calendar.delete_created needs entity_id and summary")
	}
	var start time.Time
	allDay := false
	if s := str("start_date_time"); s != "" {
		t, err := parseLocal(s, c.opts.Location)
		if err != nil {
			return fmt.Errorf("start_date_time %q: %w", s, err)
		}
		start = t
	} else if s := str("start_date"); s != "" {
		t, err := time.ParseInLocation("2006-01-02", s, c.opts.Location)
		if err != nil {
			return fmt.Errorf("start_date %q: %w", s, err)
		}
		start, allDay = t, true
	} else {
		return errors.New("calendar.delete_created needs start_date_time or start_date")
	}
	events, err := c.Events(ctx, entity, start.Add(-time.Minute), start.Add(24*time.Hour))
	if err != nil {
		return err
	}
	var match []Event
	for _, ev := range events {
		if !strings.EqualFold(strings.TrimSpace(ev.Summary), summary) || ev.AllDay != allDay {
			continue
		}
		same := ev.Start.Equal(start)
		if allDay {
			same = ev.Start.In(c.opts.Location).Format("2006-01-02") == start.Format("2006-01-02")
		}
		if same {
			match = append(match, ev)
		}
	}
	if len(match) != 1 {
		return fmt.Errorf("found %d events %q at %s in %s, so nothing was taken back", len(match), summary,
			start.Format("2006-01-02 15:04"), entity)
	}
	if err := c.opts.Delete(ctx, entity, match[0].UID, match[0].RecurrenceID); err != nil {
		return err
	}
	c.log.Info("added event taken back", "calendar", entity)
	return nil
}

// parseLocal reads "2006-01-02 15:04" (with or without seconds, or with a T)
// in the given time zone.
func parseLocal(s string, loc *time.Location) (time.Time, error) {
	s = strings.Replace(s, "T", " ", 1)
	for _, layout := range []string{"2006-01-02 15:04:05", "2006-01-02 15:04"} {
		if t, err := time.ParseInLocation(layout, s, loc); err == nil {
			return t, nil
		}
	}
	return time.Time{}, errors.New("not a time like 2026-10-25 16:00")
}
