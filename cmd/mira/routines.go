package main

import (
	"context"
	"fmt"
	"slices"
	"sort"
	"strings"
	"sync"
	"time"

	"github.com/miraassist/mira-app/internal/channels/haconv"
	haws "github.com/miraassist/mira-app/internal/ha/ws"
	"github.com/miraassist/mira-app/internal/i18n"
	"github.com/miraassist/mira-app/internal/routines"
	"github.com/miraassist/mira-app/internal/watch"
)

// routineSource reads the logbook and the recorder for the routines'
// search through the websocket, filtered by Home Assistant.
type routineSource struct{ ha *haws.Client }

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

func (s routineSource) History(ctx context.Context, ids []string, start, end time.Time) (map[string][]haws.Change, error) {
	return s.ha.Histories(ctx, ids, start, end)
}

// The domains whose switchings count (docs/spec/routines.md, decisions 5
// and 21) and the device classes a scene reads around an action.
var (
	routineDomains = []string{"light", "switch", "cover", "climate", "fan", "lock", "alarm_control_panel", "scene", "script"}
	openingClasses = []string{"door", "window", "garage_door", "opening"}
	motionClasses  = []string{"motion", "occupancy", "presence"}
)

// routineHouse is what the search needs of the house: the switched
// entities without the label "Mira: nicht überwachen", their names and
// areas, the persons, and the sensors a scene reads, from the registries
// and one read of the states of the domains they are in.
func (a *app) routineHouse(ctx context.Context) (routines.House, error) {
	snap := a.structure.Snapshot()
	h := routines.House{Names: map[string]string{}, Areas: map[string]string{}, UserPerson: map[string]string{},
		Persons: map[string]string{}, Motion: map[string][]string{}, Lux: map[string]string{}, Location: time.Local}
	for id, e := range snap.Entities {
		domain, _, _ := strings.Cut(id, ".")
		if !slices.Contains(routineDomains, domain) || slices.Contains(e.Labels, watch.LabelDontWatch) {
			continue
		}
		h.Switched = append(h.Switched, id)
		h.Names[id] = snap.EntityLabel[id]
		h.Areas[id] = snap.EntityArea[id]
	}
	sort.Strings(h.Switched)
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
// when the recorder reaches less than 3 weeks (decision 17) and names every
// scene it had to leave out.
func (a *app) routineSearch(ctx context.Context) (routines.Result, error) {
	h, err := a.routineHouse(ctx)
	if err != nil {
		return routines.Result{}, err
	}
	now := a.store.Now()
	own, err := a.store.UserActions(ctx, now.Add(-routines.Window))
	if err != nil {
		return routines.Result{}, fmt.Errorf("Mira's switchings: %w", err)
	}
	res, err := routines.Search(ctx, routineSource{a.ha}, h, own, now, nil)
	if err != nil {
		return res, err
	}
	a.routineProblem.set(res.Short, res.Reach, a.lang)
	for _, s := range res.Skipped {
		a.log.Warn("routines: a scene left out, its history could not be read", "scene", s)
	}
	a.log.Info("routines searched", "result", res.Describe())
	return res, nil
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
}
