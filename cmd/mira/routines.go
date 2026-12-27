package main

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"log/slog"
	"slices"
	"sort"
	"strings"
	"sync"
	"time"

	"github.com/miraassist/mira-app/internal/channels/haconv"
	"github.com/miraassist/mira-app/internal/excerpt"
	"github.com/miraassist/mira-app/internal/ha/structure"
	haws "github.com/miraassist/mira-app/internal/ha/ws"
	"github.com/miraassist/mira-app/internal/i18n"
	"github.com/miraassist/mira-app/internal/routines"
	"github.com/miraassist/mira-app/internal/store"
	"github.com/miraassist/mira-app/internal/tools"
	"github.com/miraassist/mira-app/internal/watch"
)

// RoutineSkill is the skill of the nightly job and of the routine offers
// (docs/spec/routines.md).
const RoutineSkill = "routine-anbieten"

// routineNight is the last search's dossiers, which routine_found checks a
// draft against; a new search replaces them.
type routineNight struct {
	mu       sync.Mutex
	dossiers []routines.Dossier
	// searched is when they were found: only a routine kept since then is
	// offered (decision 23); zero before the first search since the start.
	searched time.Time
	// given are an eval scenario's dossiers, which routine_dossiers gives
	// instead of searching (docs/spec/evals.md, Routines); only in eval mode.
	given []routines.Dossier
	fixed bool
}

// give takes an eval scenario's dossiers at its reset; nil: none.
func (n *routineNight) give(raw json.RawMessage) error {
	var d []routines.Dossier
	if len(raw) > 0 && string(raw) != "null" {
		if err := json.Unmarshal(raw, &d); err != nil {
			return fmt.Errorf("routine_dossiers %q not understood: %w", excerpt.Bytes(raw), err)
		}
	}
	n.mu.Lock()
	defer n.mu.Unlock()
	n.given, n.fixed = d, len(raw) > 0 && string(raw) != "null"
	return nil
}

// evalRoutines takes an eval scenario's dossiers (docs/spec/evals.md,
// Routines), after the store's reset.
func (a *app) evalRoutines(_ context.Context, dossiers json.RawMessage) error {
	return a.routineNight.give(dossiers)
}

// eval are the eval's dossiers, if it gave some.
func (n *routineNight) eval() ([]routines.Dossier, bool) {
	n.mu.Lock()
	defer n.mu.Unlock()
	return n.given, n.fixed
}

func (n *routineNight) set(d []routines.Dossier, at time.Time) {
	n.mu.Lock()
	defer n.mu.Unlock()
	n.dossiers, n.searched = d, at
}

func (n *routineNight) searchedAt() time.Time {
	n.mu.Lock()
	defer n.mu.Unlock()
	return n.searched
}

func (n *routineNight) get(id int) (routines.Dossier, bool) {
	n.mu.Lock()
	defer n.mu.Unlock()
	if id < 1 || id > len(n.dossiers) {
		return routines.Dossier{}, false
	}
	return n.dossiers[id-1], true
}

// routineTools are the nightly job's tools (docs/spec/routines.md, step 3):
// routine_dossiers runs the search, routine_found keeps a routine after
// checking its draft against the dossier (RO-15). Both come with the skill
// routine-anbieten, to its job too.
//
// Their texts follow the job's language (docs/spec/i18n.md, step 5).
func (a *app) routineTools() []tools.InternalTool {
	return tools.PerLang(a.lang, a.routineToolsIn)
}

func (a *app) routineToolsIn(l i18n.Lang) []tools.InternalTool {
	t := i18n.Pick(routineToolTexts, l)
	out := []tools.InternalTool{
		{
			Name: "routine_dossiers", Description: t.dossiers, Skill: RoutineSkill, Background: true, ReadOnly: true,
			Schema: `{"type":"object","properties":{}}`,
			Run: func(ctx context.Context, _ tools.Invocation) (string, error) {
				// The dossiers hold every person's scenes: only for a run on
				// behalf of every person (docs/spec/scheduled-jobs.md,
				// decision 16).
				if !tools.EveryoneFrom(ctx) {
					return "", errors.New(t.notEveryone)
				}
				var res routines.Result
				if d, ok := a.routineNight.eval(); ok {
					a.log.Info("routines: the eval scenario's dossiers, no search", "dossiers", len(d))
					res = routines.Result{Dossiers: d, Reach: routines.Window}
				} else {
					var err error
					if res, err = a.routineSearch(ctx); err != nil {
						// The model only gets the error and ends its run in
						// silence; the log names it.
						a.log.Warn("routines: the search failed; nothing found tonight, tried again next night", "error", err)
						return "", err
					}
				}
				a.routineNight.set(res.Dossiers, a.store.Now())
				return routineDossiersResult(res)
			},
		},
		{
			Name: "routine_found", Description: t.found, Skill: RoutineSkill, Background: true,
			Schema: routineFoundSchema,
			Run: func(ctx context.Context, inv tools.Invocation) (string, error) {
				if !tools.EveryoneFrom(ctx) {
					return "", errors.New(t.notEveryone)
				}
				return a.routineFound(ctx, inv.Args)
			},
		},
	}
	out = append(out, a.routineAnswerTools()...)
	return out
}

// routineDossiersResult is the dossiers for the model, numbered from 1.
func routineDossiersResult(res routines.Result) (string, error) {
	type numbered struct {
		ID int `json:"id"`
		routines.Dossier
	}
	out := struct {
		Dossiers     []numbered `json:"dossiers"`
		Waiting      int        `json:"waiting_for_next_night,omitempty"`
		RecorderDays int        `json:"recorder_days"`
	}{Dossiers: []numbered{}, Waiting: res.Waiting, RecorderDays: int(res.Reach.Hours() / 24)}
	for i, d := range res.Dossiers {
		out.Dossiers = append(out.Dossiers, numbered{ID: i + 1, Dossier: d})
	}
	b, err := json.Marshal(out)
	return string(b), err
}

// routineFound checks a draft against its dossier and keeps the routine.
func (a *app) routineFound(ctx context.Context, args json.RawMessage) (string, error) {
	var in struct {
		Dossier int `json:"dossier"`
		routines.Draft
	}
	if err := json.Unmarshal(args, &in); err != nil {
		return "", fmt.Errorf("%q not understood: %w", excerpt.Bytes(args), err)
	}
	d, ok := a.routineNight.get(in.Dossier)
	if !ok {
		return "", fmt.Errorf("no dossier %d of tonight's search; call routine_dossiers first and take an id it gives", in.Dossier)
	}
	if err := d.Check(in.Draft); err != nil {
		a.log.Info("routines: a draft refused", "entity", d.Entity, "action", d.Action, "reason", err)
		return "", err
	}
	r := d.Routine(in.Draft)
	// A routine already answered is not kept again (decision 8).
	if old, err := a.store.Routine(ctx, r.Key); err == nil && old.Answer != "" {
		err := fmt.Errorf("the routine %s was answered already (%s); leave it out", r.Key, old.Answer)
		a.log.Info("routines: a draft refused", "entity", d.Entity, "action", d.Action, "reason", err)
		return "", err
	} else if err != nil && !errors.Is(err, store.ErrNotFound) {
		return "", fmt.Errorf("reading the routine %s: %w", r.Key, err)
	}
	draft, err := json.Marshal(r.Draft)
	if err != nil {
		return "", err
	}
	if err := a.store.PutRoutine(ctx, store.FoundRoutine{Key: r.Key, Entity: r.Entity, Action: r.Action, Person: r.Person,
		Draft: string(draft), FoundAt: a.store.Now()}); err != nil {
		return "", fmt.Errorf("keeping the routine %s: %w", r.Key, err)
	}
	a.log.Info("routines: a routine kept", "key", r.Key, "person", r.Person)
	return "kept: " + r.Key, nil
}

var routineFoundSchema = `{"type":"object","properties":{
"dossier":{"type":"integer","description":"The dossier's id from routine_dossiers."},
"trigger":{"type":"object","description":"What the routine hangs on.","properties":{
  "kind":{"type":"string","enum":["time","sun","event"]},
  "time":{"type":"string","description":"kind time: the time of day, HH:MM."},
  "sun":{"type":"string","enum":["sunset","sunrise"],"description":"kind sun."},
  "offset_minutes":{"type":"integer","description":"kind sun: minutes after it, negative before."},
  "event":{"type":"string","description":"kind event: one of the dossier's events in before, exactly as written there."}},
  "required":["kind"]},
"conditions":{"type":"array","items":{"type":"string"},"description":"What must hold, each exactly as in the dossier's always; none when nothing is needed."},
"days":{"type":"string","description":"daily, workdays, weekends, or weekdays such as mon,tue,wed."},
"wording":{"type":"string","description":"The routine in one short spoken sentence, for the offer: what the person does."},
"proposal":{"type":"string","description":"What Mira would do from now on and why, in one or two short spoken sentences, without entity ids; the offer asks \"Passt das?\" after it."}},
"required":["dossier","trigger","days","wording","proposal"]}`

// notEveryone answers a routine tool outside a run for every person.
type routineTexts struct{ dossiers, found, notEveryone string }

var routineToolTexts = map[i18n.Lang]routineTexts{
	i18n.DE: {
		dossiers:    "Die Dossiers der Nacht: wiederkehrende Schaltungen der Bewohner mit ihren Szenen (Uhrzeit, Abstand zur Sonne, wer zu Hause war, Helligkeit, Wetter, was in den 15 Minuten davor geschah) und was der Code gezählt hat (was in jeder Szene galt: always; was davor kam und wie oft in Kontrollfenstern ohne die Schaltung: before). Nur für den nächtlichen Auftrag.",
		found:       "Eine Routine behalten, die du in einem Dossier erkannt hast: woran sie hängt (Uhrzeit, Sonne mit Abstand oder ein Ereignis aus before), die Bedingungen aus always, die Tage, ein Satz, was die Person tut, und ein oder zwei Sätze, was Mira künftig tun würde und warum. Mira prüft den Entwurf gegen das Dossier und sagt, was nicht passt; was schon beantwortet ist (already_answered), behält sie nicht noch einmal.",
		notEveryone: "Nur in einem Lauf für alle Personen (owner: alle).",
	},
	i18n.EN: {
		dossiers:    "The night's dossiers: switchings the household repeats, with their scenes (time, offset from the sun, who was home, brightness, weather, what happened in the 15 minutes before) and what the code counted (what held in every scene: always; what came before and how often in control windows without the switching: before). Only for the nightly job.",
		found:       "Keep a routine you recognised in a dossier: what it hangs on (a time, the sun with an offset, or an event from before), the conditions from always, the days, one sentence of what the person does, and one or two of what Mira would do from now on and why. Mira checks the draft against the dossier and says what does not fit; what was already answered (already_answered) she does not keep again.",
		notEveryone: "Only in a run for every person (owner: alle).",
	},
	i18n.IT: {
		dossiers:    "I dossier della notte: azioni che la famiglia ripete, con le loro scene (ora, distanza dal sole, chi era in casa, luminosità, meteo, cosa è successo nei 15 minuti prima) e ciò che il codice ha contato (ciò che valeva in ogni scena: always; ciò che è venuto prima e quanto spesso nelle finestre di controllo senza l'azione: before). Solo per l'incarico notturno.",
		found:       "Conserva una routine che hai riconosciuto in un dossier: da cosa dipende (un'ora, il sole con una distanza o un evento da before), le condizioni da always, i giorni, una frase su cosa fa la persona e una o due su cosa farebbe Mira d'ora in poi e perché. Mira confronta la bozza con il dossier e dice cosa non torna; ciò che ha già una risposta (already_answered) non lo conserva una seconda volta.",
		notEveryone: "Solo in un'esecuzione per tutte le persone (owner: alle).",
	},
}

var errNoHA = errors.New("no connection to Home Assistant")

// routineSource reads the logbook and the recorder for the routines'
// search through the websocket, filtered by Home Assistant.
type routineSource struct {
	ha   *haws.Client
	snap structure.Snapshot
	log  *slog.Logger
}

func (s routineSource) Logbook(ctx context.Context, ids []string, start, end time.Time) ([]routines.LogEntry, error) {
	rows, err := s.ha.Logbook(ctx, ids, start, end)
	if err != nil {
		return nil, err
	}
	out := make([]routines.LogEntry, len(rows))
	for i, r := range rows {
		out[i] = routines.LogEntry{EntityID: r.EntityID, State: r.State, At: r.At, UserID: r.UserID, EventType: r.EventType}
	}
	return out, nil
}

// CoverCalls are the recorded calls on covers with their entities. A call
// whose data does not parse is left out with a warning; its data is not
// shown, as no recorded call's is.
func (s routineSource) CoverCalls(ctx context.Context, start, end time.Time) ([]routines.Call, error) {
	rows, err := s.ha.ActionCalls(ctx, "cover", start, end)
	if err != nil {
		return nil, err
	}
	out := make([]routines.Call, 0, len(rows))
	for _, r := range rows {
		c, err := coverCall(r, s.snap)
		if err != nil {
			s.log.Warn("routines: a recorded call on a cover left out", "service", r.Service, "at", r.At, "error", err)
			continue
		}
		out = append(out, c)
	}
	return out, nil
}

// coverCall reads a recorded call's targets and position. Home Assistant
// records the data as the caller gave it: one target or a list, the position
// a number or its text.
func coverCall(r haws.ActionCall, snap structure.Snapshot) (routines.Call, error) {
	c := routines.Call{At: r.At, Service: r.Service, UserID: r.UserID, EventType: r.EventType}
	var d struct {
		Entity   oneOrMany   `json:"entity_id"`
		Device   oneOrMany   `json:"device_id"`
		Area     oneOrMany   `json:"area_id"`
		Floor    oneOrMany   `json:"floor_id"`
		Label    oneOrMany   `json:"label_id"`
		Position json.Number `json:"position"`
	}
	if len(r.Data) > 0 {
		if err := json.Unmarshal(r.Data, &d); err != nil {
			return c, errors.New("its data does not parse (not shown)")
		}
	}
	if d.Position != "" {
		p, err := d.Position.Float64()
		if err != nil {
			return c, errors.New("its position is no number")
		}
		c.Position = &p
	}
	add := func(id string) {
		if strings.HasPrefix(id, "cover.") && !slices.Contains(c.EntityIDs, id) {
			c.EntityIDs = append(c.EntityIDs, id)
		}
	}
	for _, id := range d.Entity {
		add(id)
	}
	if len(d.Device)+len(d.Area)+len(d.Floor)+len(d.Label) == 0 && !slices.Contains(d.Entity, "all") {
		return c, nil
	}
	for id, e := range snap.Entities {
		area := snap.EntityArea[id]
		if slices.Contains(d.Entity, "all") || slices.Contains(d.Device, e.DeviceID) || slices.Contains(d.Area, area) ||
			slices.Contains(d.Floor, snap.AreaFloor[area]) ||
			slices.ContainsFunc(e.Labels, func(l string) bool { return slices.Contains(d.Label, l) }) {
			add(id)
		}
	}
	sort.Strings(c.EntityIDs)
	return c, nil
}

// oneOrMany is a target of a call: one id, several with commas, or a list.
type oneOrMany []string

func (o *oneOrMany) UnmarshalJSON(b []byte) error {
	var one string
	if json.Unmarshal(b, &one) == nil {
		for _, id := range strings.Split(one, ",") {
			if id = strings.TrimSpace(id); id != "" {
				*o = append(*o, id)
			}
		}
		return nil
	}
	return json.Unmarshal(b, (*[]string)(o))
}

func (s routineSource) History(ctx context.Context, ids []string, start, end time.Time) (map[string][]haws.Change, error) {
	return s.ha.Histories(ctx, ids, start, end)
}

// The domains whose switchings count (docs/spec/routines.md, decisions 4
// and 5: no media players, locks or alarm panels) and the device classes a
// scene reads around an action.
var (
	routineDomains = []string{"light", "switch", "cover", "climate", "fan", "scene", "script"}
	openingClasses = []string{"door", "window", "garage_door", "opening"}
	motionClasses  = []string{"motion", "occupancy", "presence"}
)

// routineSwitched are the entities whose switchings count, sorted: exposed
// to Mira, for what she may not switch she can offer nothing (decisions 4, 5,
// 25 and 28).
func routineSwitched(snap structure.Snapshot) []string {
	var out []string
	for id, e := range snap.Entities {
		domain, _, _ := strings.Cut(id, ".")
		if !snap.ExposedEntities[id] || !slices.Contains(routineDomains, domain) || slices.Contains(e.Labels, watch.LabelDontWatch) || snap.Confirm[id] ||
			snap.OfSatellite(id) {
			continue
		}
		out = append(out, id)
	}
	sort.Strings(out)
	return out
}

// routineHouse is what the search needs of the house: the switched
// entities without the labels "Mira: nicht überwachen" and "Mira:
// nachfragen" (decision 4) and without the satellites' own parts
// (decision 25), their names and areas, the persons, and the sensors a scene reads, from the registries
// and one read of the states of the domains they are in.
func (a *app) routineHouse(ctx context.Context) (routines.House, error) {
	snap := a.structure.Snapshot()
	h := routines.House{Names: map[string]string{}, Areas: map[string]string{}, UserPerson: map[string]string{},
		Persons: map[string]string{}, Motion: map[string][]string{}, Lux: map[string]string{}, Location: time.Local}
	for _, id := range routineSwitched(snap) {
		h.Switched = append(h.Switched, id)
		h.Names[id] = snap.EntityLabel[id]
		h.Areas[id] = snap.EntityArea[id]
	}
	for key, p := range a.cfg.Persons {
		if p.Entity != "" {
			h.Persons[key] = p.Entity
		}
		if p.UserID != "" {
			h.UserPerson[p.UserID] = key
		}
	}
	states, err := a.ha.GetStates(ctx, haws.StateFilter{Domains: []string{"binary_sensor", "sensor", "weather", "media_player"}})
	if err != nil {
		return h, fmt.Errorf("the states of the sensors: %w", err)
	}
	for _, s := range states {
		if _, ok := snap.Entities[s.EntityID]; !ok {
			continue // switched off in Home Assistant
		}
		domain, _, _ := strings.Cut(s.EntityID, ".")
		class, _ := s.Attributes["device_class"].(string)
		area := snap.EntityArea[s.EntityID]
		switch {
		case domain == "binary_sensor" && strings.HasPrefix(s.EntityID, "binary_sensor.workday"):
			if h.Workday == "" {
				h.Workday = s.EntityID
			}
		case domain == "binary_sensor" && slices.Contains(openingClasses, class):
			h.Openings = append(h.Openings, s.EntityID)
		case domain == "binary_sensor" && slices.Contains(motionClasses, class) && area != "":
			h.Motion[area] = append(h.Motion[area], s.EntityID)
		case domain == "sensor" && class == "illuminance" && area != "":
			if h.Lux[area] == "" {
				h.Lux[area] = s.EntityID
			}
		case domain == "weather":
			if h.Weather == "" {
				h.Weather = s.EntityID
			}
		case domain == "media_player":
			h.Media = append(h.Media, s.EntityID)
		}
	}
	sort.Strings(h.Openings)
	sort.Strings(h.Media)
	return h, nil
}

// routineSearch is a night's search (docs/spec/routines.md, step 2): the
// house, Mira's switchings of the window, the dossiers. It keeps the repair
// when the recorder reaches less than 3 weeks (decision 12) and names every
// scene it had to leave out.
func (a *app) routineSearch(ctx context.Context) (routines.Result, error) {
	if a.ha == nil {
		return routines.Result{}, errNoHA
	}
	if !a.structure.Snapshot().ExposureKnown {
		return routines.Result{}, errors.New("which entities Mira may switch is not known yet: the integration has not sent its list")
	}
	h, err := a.routineHouse(ctx)
	if err != nil {
		return routines.Result{}, err
	}
	now := a.store.Now()
	own, err := a.store.UserActions(ctx, now.Add(-routines.Window))
	if err != nil {
		return routines.Result{}, fmt.Errorf("Mira's switchings: %w", err)
	}
	// What was answered goes into the dossiers (decisions 8 and 11).
	found, err := a.store.Routines(ctx)
	if err != nil {
		return routines.Result{}, fmt.Errorf("the routines found: %w", err)
	}
	answered := map[string][]string{}
	for _, r := range found {
		if r.Answer != "" {
			k := r.Entity + "\x00" + r.Action
			answered[k] = append(answered[k], answerWord(r.Answer)+": "+routines.HangsOn(r.Key))
		}
	}
	res, err := routines.Search(ctx, routineSource{ha: a.ha, snap: a.structure.Snapshot(), log: a.log}, h, own, now, func(entity, action string) []string {
		return answered[entity+"\x00"+action]
	})
	if err != nil {
		return res, err
	}
	a.routineProblem.set(res.Short, res.Reach, a.lang)
	if res.CallsFailed != nil {
		a.log.Warn("routines: the covers' action calls could not be read; tonight without positions", "error", res.CallsFailed)
	}
	for _, s := range res.Skipped {
		a.log.Warn("routines: a scene left out, its history could not be read", "scene", s)
	}
	a.log.Info("routines searched", "result", res.Describe())
	return res, nil
}

// answerWord names an answer in a dossier: a no, a task, no task possible.
func answerWord(answer string) string {
	if answer == store.RoutineYes {
		return "task"
	}
	return answer
}

// routineProblem is the repair of a recorder that keeps too little.
type routineProblem struct {
	mu   sync.Mutex
	text string
}

func (p *routineProblem) set(short bool, reach time.Duration, lang i18n.Lang) {
	p.mu.Lock()
	defer p.mu.Unlock()
	p.text = ""
	if short {
		p.text = fmt.Sprintf(i18n.Pick(recorderTexts, lang), int(reach.Hours()/24))
	}
}

// problem is the repair, if there is one.
func (p *routineProblem) problem() (haconv.Problem, bool) {
	p.mu.Lock()
	defer p.mu.Unlock()
	if p.text == "" {
		return haconv.Problem{}, false
	}
	return haconv.Problem{Source: "routines", Name: "recorder", Text: p.text}, true
}

var recorderTexts = map[i18n.Lang]string{
	i18n.DE: "Home Assistant hebt seinen Verlauf nur %d Tage auf. Damit Mira wiederkehrende Abläufe gut erkennt, braucht sie mindestens 3 Wochen: Setze in der configuration.yaml unter recorder den Wert purge_keep_days auf 42 und starte Home Assistant neu.",
	i18n.EN: "Home Assistant keeps its history for only %d days. To notice routines well, Mira needs at least 3 weeks: set purge_keep_days under recorder to 42 in configuration.yaml and restart Home Assistant.",
	i18n.IT: "Home Assistant conserva la sua cronologia solo per %d giorni. Per riconoscere bene le routine, Mira ha bisogno di almeno 3 settimane: in configuration.yaml, sotto recorder, imposta purge_keep_days a 42 e riavvia Home Assistant.",
}
