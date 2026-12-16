package startools

import (
	"context"
	"encoding/json"
	"fmt"
	"slices"
	"strings"

	"github.com/miraassist/mira-app/internal/clock"
	"go.starlark.net/starlark"
	"go.starlark.net/starlarkstruct"
)

// HA is how the module ha reads Home Assistant (docs/spec/api-tools.md,
// decision 24): the entities of an integration from Mira's copy of the
// entity registry, and one entity's state with its attributes. The module
// lets a tool see only entities exposed to Assist.
type HA interface {
	// Entities are the integration's entities that are not switched off,
	// sorted by entity id, each with whether it is exposed to Assist; none
	// when it has none or the registry is not read yet.
	Entities(integration string) []HAEntity
	// Entity is the integration an entity belongs to, by the registry, and
	// whether it is exposed to Assist; "" when the registry does not know
	// the entity. While Mira does not know what is exposed, nothing is.
	Entity(entityID string) (integration string, exposed bool)
	// State is Home Assistant's state object of the entity
	// (GET /api/states/<entity_id>): entity_id, state, attributes, ….
	State(ctx context.Context, entityID string) (json.RawMessage, error)
}

// HAEntity is one entry of the registry as ha.entities gives it.
type HAEntity struct {
	EntityID, UniqueID, Name string
	// Exposed is whether the entity is exposed to Assist; ha.entities
	// leaves out those that are not.
	Exposed bool
}

// haModule is the module ha of a tools.star.
var haModule = &starlarkstruct.Module{Name: "ha", Members: starlark.StringDict{
	"entities": starlark.NewBuiltin("ha.entities", haEntities),
	"state":    starlark.NewBuiltin("ha.state", haState),
}}

// haCall is the call a function of ha runs in, with Home Assistant; an
// error when it runs while tools.star loads or Mira cannot read Home
// Assistant here.
func haCall(thread *starlark.Thread, b *starlark.Builtin) (*call, error) {
	c, _ := thread.Local("call").(*call)
	if c == nil {
		return nil, fmt.Errorf("%s works only inside a tool, not while %s loads", b.Name(), FileName)
	}
	if c.env.HA == nil {
		return nil, &apiError{fmt.Errorf("%s: Home Assistant cannot be read here", b.Name())}
	}
	return c, nil
}

// haEntities is ha.entities(integration): the integration's entities
// exposed to Assist with entity_id, unique_id and name, for an integration
// under tools.integrations only.
func haEntities(thread *starlark.Thread, b *starlark.Builtin, args starlark.Tuple, kwargs []starlark.Tuple) (starlark.Value, error) {
	var integration string
	if err := starlark.UnpackArgs(b.Name(), args, kwargs, "integration", &integration); err != nil {
		return nil, err
	}
	c, err := haCall(thread, b)
	if err != nil {
		return nil, err
	}
	if !slices.Contains(c.env.Integrations, integration) {
		c.f.log.Warn("starlark tool: reading an integration refused", "skill", c.skill, "tool", c.tool, "integration", integration)
		return nil, &apiError{fmt.Errorf("%s may not read the integration %s: only those under tools.integrations in SKILL.md", c.tool, integration)}
	}
	var out []starlark.Value
	for _, e := range c.env.HA.Entities(integration) {
		if !e.Exposed {
			continue
		}
		out = append(out, starlarkstruct.FromStringDict(starlark.String("entity"), starlark.StringDict{
			"entity_id": starlark.String(e.EntityID),
			"unique_id": starlark.String(e.UniqueID),
			"name":      starlark.String(e.Name),
		}))
	}
	return starlark.NewList(out), nil
}

// haState is ha.state(entity_id): ok, state, attributes and error, for an
// entity exposed to Assist of an integration under tools.integrations only.
// What Home
// Assistant cannot give is ok False with the error, for the function to
// decide.
func haState(thread *starlark.Thread, b *starlark.Builtin, args starlark.Tuple, kwargs []starlark.Tuple) (starlark.Value, error) {
	var id string
	if err := starlark.UnpackArgs(b.Name(), args, kwargs, "entity_id", &id); err != nil {
		return nil, err
	}
	c, err := haCall(thread, b)
	if err != nil {
		return nil, err
	}
	integration, exposed := c.env.HA.Entity(id)
	if integration == "" || !slices.Contains(c.env.Integrations, integration) {
		of := integration
		if of == "" {
			of = "no integration Mira knows"
		}
		c.f.log.Warn("starlark tool: reading an entity refused", "skill", c.skill, "tool", c.tool, "entity", id, "integration", of)
		return nil, &apiError{fmt.Errorf("%s may not read %s (%s): only entities of the integrations under tools.integrations in SKILL.md",
			c.tool, id, of)}
	}
	if !exposed {
		c.f.log.Warn("starlark tool: reading an entity refused", "skill", c.skill, "tool", c.tool, "entity", id,
			"integration", integration, "reason", "not exposed to Assist")
		return nil, &apiError{fmt.Errorf("%s may not read %s: it is not exposed to Assist; the owner can expose it in Home Assistant under Settings, Voice assistants, Expose",
			c.tool, id)}
	}
	start := clock.Or(c.env.Clock).Now()
	raw, err := c.env.HA.State(c.ctx, id)
	ev := Event{Kind: "ha", Entity: id, MS: clock.Or(c.env.Clock).Since(start).Milliseconds(), Size: len(raw)}
	failed := func(why string) (starlark.Value, error) {
		ev.Error = why
		c.events = append(c.events, ev)
		c.f.log.Warn("starlark tool could not read an entity", "skill", c.skill, "tool", c.tool, "entity", id, "ms", ev.MS, "error", why)
		return haResult(false, "", starlark.NewDict(0), why), nil
	}
	if err != nil {
		return failed(err.Error())
	}
	var st struct {
		State      string          `json:"state"`
		Attributes json.RawMessage `json:"attributes"`
	}
	if err := json.Unmarshal(raw, &st); err != nil {
		return failed(fmt.Sprintf("home assistant's state of %s does not read: %v", id, err))
	}
	attrs := starlark.Value(starlark.NewDict(0))
	if s := strings.TrimSpace(string(st.Attributes)); strings.HasPrefix(s, "{") {
		if jsonDepth(s, maxJSONDepth) > maxJSONDepth {
			return failed(tooDeep("the attributes of " + id).Error())
		}
		v, err := starlark.Call(thread, jsonModule.Members["decode"], starlark.Tuple{starlark.String(s)}, nil)
		if err != nil {
			return failed(fmt.Sprintf("the attributes of %s do not decode: %v", id, err))
		}
		attrs = v
	}
	ev.Start = string(raw)
	if len(ev.Start) > startLen {
		ev.Start = ev.Start[:startLen] + "…"
	}
	c.events = append(c.events, ev)
	c.f.log.Info("starlark tool read an entity", "skill", c.skill, "tool", c.tool, "entity", id, "ms", ev.MS, "bytes", len(raw))
	return haResult(true, st.State, attrs, ""), nil
}

func haResult(ok bool, state string, attrs starlark.Value, failure string) starlark.Value {
	return starlarkstruct.FromStringDict(starlark.String("state"), starlark.StringDict{
		"ok":         starlark.Bool(ok),
		"state":      starlark.String(state),
		"attributes": attrs,
		"error":      starlark.String(failure),
	})
}
