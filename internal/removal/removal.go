// Package removal cleans up what Mira made in Home Assistant when her
// integration is removed (docs/spec/removal.md): her automations, the skill
// scripts and the blueprints, through the same config APIs and blueprint
// commands she made them with. The labels are the integration's own and go
// there.
package removal

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"log/slog"
	"slices"
	"strings"
	"sync"
	"time"

	"github.com/miraassist/mira-app/internal/excerpt"
	"github.com/miraassist/mira-app/internal/ha/automation"
	haws "github.com/miraassist/mira-app/internal/ha/ws"
	"github.com/miraassist/mira-app/internal/retry"
)

// HA is what the cleanup needs of Home Assistant.
type HA interface {
	automation.HA
	DeleteScriptConfig(ctx context.Context, id string) error
}

// Caller sends one command over Home Assistant's websocket.
type Caller interface {
	Call(ctx context.Context, command map[string]any) (json.RawMessage, error)
}

// Own is Mira's note of her automations, with the list of them.
type Own interface {
	automation.Own
	OwnAutomations(ctx context.Context) ([]string, error)
}

// Policy is the spec's step 2: a lost connection, a timeout, a 429 or a 5xx
// is tried again, at most 3 times, waiting 1 s, then 2 s.
var Policy = retry.Policy{Attempts: 3, First: time.Second, Growth: retry.Exponential}

// Folders are the blueprint folders that are Mira's: her own (watches) and
// the skills' (docs/spec/removal.md, What Mira leaves).
var Folders = []string{"mira/", "mira_skills/"}

type Options struct {
	HA  HA
	Own Own
	// Scripts are the ids of the skill scripts the switched-on skills
	// declare (mira_skill_<skill>_<id>).
	Scripts func() []string
	Logger  *slog.Logger
	// Policy replaces Policy (tests: no waits).
	Policy *retry.Policy
}

// Result is what the cleanup did: the counts deleted, the blueprints kept
// because something else uses them, and what failed, each with why.
type Result struct {
	Automations int      `json:"automations"`
	Scripts     int      `json:"scripts"`
	Blueprints  int      `json:"blueprints"`
	Kept        []string `json:"kept"`
	Failed      []string `json:"failed"`
}

// Cleaner runs the cleanup; one at a time.
type Cleaner struct {
	opts   Options
	log    *slog.Logger
	policy retry.Policy
	mu     sync.Mutex
}

func New(o Options) *Cleaner {
	if o.Logger == nil {
		o.Logger = slog.Default()
	}
	p := Policy
	if o.Policy != nil {
		p = *o.Policy
	}
	return &Cleaner{opts: o, log: o.Logger.With("component", "removal"), policy: p}
}

// Run is the spec's steps 1 to 6. Every failure is logged here with what
// failed and goes into the result; the rest goes on.
func (c *Cleaner) Run(ctx context.Context) Result {
	c.mu.Lock()
	defer c.mu.Unlock()
	res := Result{Kept: []string{}, Failed: []string{}}
	fail := func(what string, err error) { res.Failed = append(res.Failed, what+": "+err.Error()) }

	// 1. The automations labelled as Mira's before her notes.
	if err := automation.TakeOver(ctx, c.opts.HA, c.opts.Own, c.log); err != nil {
		c.log.Warn("could not take over the automations labelled as mira's from before; only the noted ones are deleted", "error", err)
	}

	// 2. Her automations.
	ids, err := c.opts.Own.OwnAutomations(ctx)
	if err != nil {
		c.log.Error("could not read mira's notes of her automations; none is deleted", "error", err)
		fail("reading mira's automations", err)
	}
	for _, id := range ids {
		err := c.delete(ctx, "automation", id, c.opts.HA.DeleteAutomationConfig, haws.ErrNoAutomation)
		if err != nil {
			c.log.Warn("could not delete one of mira's automations; it stays", "automation", id, "error", err)
			fail("automation "+id, err)
			continue
		}
		res.Automations++
		if err := c.opts.Own.ForgetOwnAutomation(ctx, id); err != nil {
			c.log.Warn("an automation was deleted but its note stays; harmless", "automation", id, "error", err)
		}
	}

	// 3. The skill scripts.
	var scripts []string
	if c.opts.Scripts != nil {
		scripts = c.opts.Scripts()
	}
	for _, id := range scripts {
		if err := c.delete(ctx, "script", id, c.opts.HA.DeleteScriptConfig, haws.ErrNoScript); err != nil {
			c.log.Warn("could not delete a skill script; it stays", "script", id, "error", err)
			fail("script "+id, err)
			continue
		}
		res.Scripts++
	}

	// 4. The reloads: once they return, the deleted ones' entities are gone
	// and their blueprints free (checked on the test HA 2026-12-08).
	if res.Automations > 0 {
		c.reload(ctx, "automation", &res)
	}
	if res.Scripts > 0 {
		c.reload(ctx, "script", &res)
	}

	// 5. The blueprints.
	for _, domain := range []string{"automation", "script"} {
		c.blueprints(ctx, domain, &res)
	}

	c.log.Info("mira cleaned up home assistant", "automations", res.Automations, "scripts", res.Scripts,
		"blueprints", res.Blueprints, "kept", len(res.Kept), "failed", len(res.Failed))
	return res
}

// delete removes one automation or script; one Home Assistant no longer has
// counts as deleted.
func (c *Cleaner) delete(ctx context.Context, kind, id string, del func(context.Context, string) error, missing error) error {
	err := retry.Do(ctx, c.policy, func(ctx context.Context) error {
		err := del(ctx, id)
		if errors.Is(err, missing) {
			return retry.Fatal(err)
		}
		return err
	}, retry.Warn(c.log, "deleting a "+kind, c.policy, kind, id))
	if errors.Is(err, missing) {
		c.log.Info("already gone from home assistant", kind, id)
		return nil
	}
	return err
}

func (c *Cleaner) reload(ctx context.Context, domain string, res *Result) {
	err := retry.Do(ctx, c.policy, func(ctx context.Context) error {
		return c.opts.HA.CallService(ctx, domain, "reload", map[string]any{}, nil)
	}, retry.Warn(c.log, "reloading", c.policy, "domain", domain))
	if err != nil {
		c.log.Warn("could not reload after deleting; the blueprints are tried all the same, one still in use is kept",
			"domain", domain, "error", err)
		res.Failed = append(res.Failed, domain+".reload: "+err.Error())
	}
}

// ErrInUse: Home Assistant refuses to delete a blueprint an automation or a
// script still uses.
var ErrInUse = errors.New("the blueprint is in use")

// blueprints deletes every blueprint of domain in Mira's folders.
func (c *Cleaner) blueprints(ctx context.Context, domain string, res *Result) {
	var have map[string]json.RawMessage
	err := retry.Do(ctx, c.policy, func(ctx context.Context) error {
		raw, err := c.opts.HA.Call(ctx, map[string]any{"type": "blueprint/list", "domain": domain})
		if err != nil {
			return err
		}
		if err := json.Unmarshal(raw, &have); err != nil {
			return retry.Fatal(fmt.Errorf("blueprint/list answered %q: %w", excerpt.Bytes(raw), err))
		}
		return nil
	}, retry.Warn(c.log, "listing the blueprints", c.policy, "domain", domain))
	if err != nil {
		c.log.Error("could not list home assistant's blueprints; none of this domain is deleted", "domain", domain, "error", err)
		res.Failed = append(res.Failed, domain+" blueprints: "+err.Error())
		return
	}
	var paths []string
	for p := range have {
		if Mine(p) {
			paths = append(paths, p)
		}
	}
	slices.Sort(paths)
	for _, p := range paths {
		err := DeleteBlueprint(ctx, c.opts.HA, c.policy, c.log, domain, p)
		switch {
		case errors.Is(err, ErrInUse):
			c.log.Warn("mira's blueprint stays: something that is not mira's uses it", "domain", domain, "blueprint", p)
			res.Kept = append(res.Kept, p)
		case err != nil:
			c.log.Warn("could not delete one of mira's blueprints; it stays", "domain", domain, "blueprint", p, "error", err)
			res.Failed = append(res.Failed, "blueprint "+p+": "+err.Error())
		default:
			res.Blueprints++
		}
	}
}

// Mine tells whether a blueprint's path (as blueprint/list names it) is in
// one of Mira's folders.
func Mine(path string) bool {
	for _, f := range Folders {
		if strings.HasPrefix(path, f) {
			return true
		}
	}
	return false
}

// DeleteBlueprint deletes one blueprint, tried again by p; ErrInUse when
// Home Assistant refuses it as in use ("Blueprint in use"), not tried
// again.
func DeleteBlueprint(ctx context.Context, ha Caller, p retry.Policy, log *slog.Logger, domain, path string) error {
	return retry.Do(ctx, p, func(ctx context.Context) error {
		_, err := ha.Call(ctx, map[string]any{"type": "blueprint/delete", "domain": domain, "path": path})
		var refusal *haws.Error
		if errors.As(err, &refusal) && refusal.Message == "Blueprint in use" {
			return retry.Fatal(fmt.Errorf("%w: %w", ErrInUse, err))
		}
		return err
	}, retry.Warn(log, "deleting a blueprint", p, "blueprint", path))
}
