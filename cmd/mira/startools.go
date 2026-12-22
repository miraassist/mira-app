package main

import (
	"context"
	"encoding/json"
	"fmt"
	"log/slog"
	"slices"
	"strings"
	"sync/atomic"

	"github.com/miraassist/mira-app/internal/ha/structure"
	"github.com/miraassist/mira-app/internal/skills"
	"github.com/miraassist/mira-app/internal/startools"
	"github.com/miraassist/mira-app/internal/tools"
	"github.com/miraassist/mira-app/internal/ui"
)

// starlarkTry runs a skill's Starlark tool for an admin on the page
// ("Ausprobieren", docs/spec/api-tools.md, decision 11): the answer, every
// request and every print, and an error with its backtrace. No model, no
// hooks; a writing tool was asked for on the page before.
type starlarkTry struct{ a *app }

func (s starlarkTry) Try(ctx context.Context, who, skill, tool string, args json.RawMessage) (ui.TryResult, error) {
	a := s.a
	sk, ok := a.skillOn(skill)
	if !ok || sk.Starlark == nil {
		return ui.TryResult{}, fmt.Errorf("%w: %s", ui.ErrNoTool, skill)
	}
	if _, ok := sk.Starlark.Tool(tool); !ok {
		return ui.TryResult{}, fmt.Errorf("%w: %s %s", ui.ErrNoTool, skill, tool)
	}
	if a.oauth == nil || !sk.StarlarkUsable(a.oauth) {
		return ui.TryResult{Error: fmt.Sprintf("%s is not connected: connect it on the page Connections", skill)}, nil
	}
	res := sk.Starlark.Call(ctx, tool, args, startools.Env{Requester: a.oauth, Writes: sk.WritesTool(tool), Reader: &a.reader, Reads: sk.Reads,
		HA: &a.reader, Integrations: sk.Integrations})
	out := ui.TryResult{Text: res.Text, Events: res.Events, Backtrace: res.Backtrace}
	outcome := "ok"
	if res.Err != nil {
		out.Error = res.Err.Error()
		outcome = "failed: " + res.Err.Error()
	}
	a.log.Info("starlark tool tried on the page", "who", who, "skill", skill, "tool", tool, "requests", requests(res.Events),
		"outcome", outcome)
	return out, nil
}

func requests(evs []startools.Event) int {
	n := 0
	for _, e := range evs {
		if e.Kind == "request" {
			n++
		}
	}
	return n
}

// starlarkInfo is a skill's Starlark tools as the page shows them.
func starlarkInfo(sk skills.Skill, info *ui.SkillInfo) {
	if sk.Starlark == nil {
		return
	}
	for _, t := range sk.Starlark.Tools {
		info.Tools = append(info.Tools, ui.ToolInfo{Name: t.Name, Description: t.Description,
			Schema: json.RawMessage(t.Schema), Writes: sk.WritesTool(t.Name)})
	}
}

// starlarkReader is how a skill's Starlark tools call Mira's read-only tools
// with mira.tool (docs/spec/api-tools.md, decision 19): the registry, set
// once it is built; a tool that may change something, or that returns
// third-party text, is refused.
type starlarkReader struct {
	reg atomic.Pointer[tools.Registry]
	// speaker finds a person's speaker for mira.turn(); nil gives none.
	speaker func(ctx context.Context, person string) startools.Speaker
	foreign func(ctx context.Context, person string) []string
	// snapshot and state are Home Assistant for ha.entities and ha.state
	// (docs/spec/api-tools.md, decision 24): Mira's copy of the registry
	// and one GET /api/states/<entity_id>; set once Home Assistant is
	// set up, nil before.
	snapshot atomic.Pointer[func() structure.Snapshot]
	state    func(ctx context.Context, entityID string) (json.RawMessage, error)
	// recipe keeps a recipe's title and picture on the plan of a skill's
	// open thread (threads.SetRecipe), for mira.keep_recipe
	// (docs/spec/mealie-cooking.md, decision 12); set once the threads
	// are built, nil before.
	recipe atomic.Pointer[func(ctx context.Context, inv tools.Invocation, skill, title, picture string)]
}

// KeepRecipe keeps the recipe on the skill's open thread; before the
// threads are built it is a log line, as no thread can be open then.
func (s *starlarkReader) KeepRecipe(ctx context.Context, inv tools.Invocation, skill, title, picture string) {
	f := s.recipe.Load()
	if f == nil {
		slog.Info("no threads yet for the recipe's title and picture; they are not kept", "skill", skill, "title", title, "picture", picture)
		return
	}
	(*f)(ctx, inv, skill, title, picture)
}

// setHA gives the reader Home Assistant's registry copy and states.
func (s *starlarkReader) setHA(snapshot func() structure.Snapshot, state func(ctx context.Context, entityID string) (json.RawMessage, error)) {
	s.state = state
	s.snapshot.Store(&snapshot)
}

func (s *starlarkReader) snap() (structure.Snapshot, bool) {
	f := s.snapshot.Load()
	if f == nil {
		return structure.Snapshot{}, false
	}
	return (*f)(), true
}

// Entities are the integration's entities not switched off, sorted by
// entity id, with whether each is exposed to Assist, from the registry copy
// (no call to Home Assistant).
func (s *starlarkReader) Entities(integration string) []startools.HAEntity {
	snap, ok := s.snap()
	if !ok {
		return nil
	}
	var out []startools.HAEntity
	for _, e := range snap.Entities {
		if e.Platform == integration && e.DisabledBy == "" {
			out = append(out, startools.HAEntity{EntityID: e.EntityID, UniqueID: string(e.UniqueID), Name: e.DisplayName(),
				Exposed: snap.ExposureKnown && snap.ExposedEntities[e.EntityID]})
		}
	}
	slices.SortFunc(out, func(a, b startools.HAEntity) int { return strings.Compare(a.EntityID, b.EntityID) })
	return out
}

// Entity is the integration of the entity by the registry copy ("" for one
// it does not know) and whether it is exposed to Assist; nothing is while
// the integration has not said what is exposed.
func (s *starlarkReader) Entity(entityID string) (string, bool) {
	snap, ok := s.snap()
	if !ok {
		return "", false
	}
	return snap.Entities[entityID].Platform, snap.ExposureKnown && snap.ExposedEntities[entityID]
}

// State reads the entity's state from Home Assistant.
func (s *starlarkReader) State(ctx context.Context, entityID string) (json.RawMessage, error) {
	if s.snapshot.Load() == nil || s.state == nil {
		return nil, fmt.Errorf("home assistant is not set up yet, %s cannot be read", entityID)
	}
	return s.state(ctx, entityID)
}

// Speaker is the person's speaker for mira.turn() (docs/spec/day-overview.md,
// decision 1).
func (s *starlarkReader) Speaker(ctx context.Context, person string) startools.Speaker {
	if s.speaker == nil {
		return startools.Speaker{}
	}
	return s.speaker(ctx, person)
}

// Foreign names the calendars person may not read, for mira.turn()
// (docs/spec/personal-calendars.md, decision 14).
func (s *starlarkReader) Foreign(ctx context.Context, person string) []string {
	if s.foreign == nil {
		return nil
	}
	return s.foreign(ctx, person)
}

func (s *starlarkReader) ReadTool(ctx context.Context, name string, args json.RawMessage, turn startools.Turn) (string, bool, error) {
	reg := s.reg.Load()
	if reg == nil {
		return "", true, fmt.Errorf("%w: %s (Mira's tools are not ready yet)", startools.ErrNoTool, name)
	}
	spec, ok := reg.Lookup(name)
	if !ok {
		return "", true, fmt.Errorf("%w: %s", startools.ErrNoTool, name)
	}
	if !spec.ReadOnly {
		return "", true, fmt.Errorf("%w: %s", startools.ErrNotReadOnly, name)
	}
	if spec.WebContent {
		return "", true, fmt.Errorf("%w: %s", startools.ErrWebContent, name)
	}
	// With the turn's person, area and device, so the tool applies its
	// rules for the speaker (docs/spec/day-overview.md, decision 1).
	text, isError, err := reg.Execute(ctx, tools.Invocation{Name: name, Args: args, Person: turn.Person, Area: turn.Area, DeviceID: turn.DeviceID})
	// A third-party tool's text is the Starlark tool's now: the turn is
	// third-party as if the model had called it (docs/spec/calendar.md,
	// decision 7). Without a turn (a background job) there is nothing to
	// mark; it never writes.
	if ts := tools.TurnOf(ctx); spec.ThirdParty && ts != nil {
		ts.ForeignContext = true
	}
	return text, isError, err
}
