package agent

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"slices"
	"strings"

	"github.com/miraassist/mira-app/internal/config"
	"github.com/miraassist/mira-app/internal/decide"
	"github.com/miraassist/mira-app/internal/llm"
)

// decisionUses are Mira's own agents that ask decisions, not texts: their
// entry under agents may name a decision model (docs/spec/decision-models.md,
// decision 6). None yet; each use moves in its own spec.
var decisionUses []string

// DecisionUse reports whether one of Mira's own agents asks decisions.
func DecisionUse(name string) bool { return slices.Contains(decisionUses, name) }

// SystemOner is a model client that asks a decision model.
type SystemOner interface {
	SystemOne(ctx context.Context, body []byte) ([]byte, error)
}

// ErrNotDecision: a model asked for a decision that is not a decision
// model, where only one will do.
var ErrNotDecision = errors.New("not a decision model")

// Decide asks a decision for the use (an entry under agents, or a model's
// name with byModel): on a decision model through System One, on a
// generation model as a structured answer (docs/spec/decision-models.md,
// The building block), with the model's fallback after a failure.
func (r *Runtime) Decide(ctx context.Context, use string, req decide.Request, cc CallContext) (decide.Result, error) {
	cfg := r.o.Config()
	return r.decide(ctx, use, cfg.DecisionModelFor(use), cfg.PrivacyFor(use) == config.PrivacyLocal, req, cc)
}

// DecideOn asks a decision of the decision model name itself, for Home
// Assistant's decision tasks (decision 11): ErrNotDecision for a model that
// is none.
func (r *Runtime) DecideOn(ctx context.Context, name string, req decide.Request, cc CallContext) (decide.Result, error) {
	if m, ok := r.o.Config().Model(name); !ok || !m.IsDecision() {
		return decide.Result{}, fmt.Errorf("model %q: %w", name, ErrNotDecision)
	}
	return r.decide(ctx, "ha.evaluate", name, false, req, cc)
}

func (r *Runtime) decide(ctx context.Context, use, name string, mustBeLocal bool, req decide.Request, cc CallContext) (decide.Result, error) {
	if err := decide.Check(req); err != nil {
		return decide.Result{}, err
	}
	cfg := r.o.Config()
	var tried []string
	from := ""
	for {
		res, err := r.decideOnce(ctx, use, name, mustBeLocal, req, cc)
		if err == nil {
			attrs := []any{"use", use, "model", name, "answered_by", res.Model, "questions", len(req.Questions),
				"pictures", len(req.Pictures), "input_tokens", res.InputTokens, "generated", res.Generated}
			if res.Cost != nil {
				attrs = append(attrs, "cost_usd", *res.Cost)
			}
			if from != "" {
				attrs = append(attrs, "fallback_from", from)
			}
			r.log.Info("decision answered", attrs...)
			return res, nil
		}
		tried = append(tried, name)
		if ctx.Err() != nil {
			return decide.Result{}, err
		}
		// A generation model's run took its fallback itself.
		m, _ := cfg.Model(name)
		next, ok := cfg.Fallback(name, mustBeLocal)
		if !m.IsDecision() || !ok || slices.Contains(tried, next) {
			r.log.Warn("decision failed", "use", use, "models", strings.Join(tried, ","),
				"state", decide.StateStart(req.State), "error", err)
			return decide.Result{}, fmt.Errorf("decision of %s failed (models %s): %w", use, strings.Join(tried, ", "), err)
		}
		r.log.Warn("model failed, taking its fallback", "use", use, "model", name, "fallback", next, "error", err)
		from, name = name, next
	}
}

// decideOnce asks one model, without its fallback.
func (r *Runtime) decideOnce(ctx context.Context, use, name string, mustBeLocal bool, req decide.Request, cc CallContext) (decide.Result, error) {
	client, model, ok := r.o.Models(name)
	if !ok {
		return decide.Result{}, fmt.Errorf("no model %q", name)
	}
	if mustBeLocal && model.Privacy != config.PrivacyLocal {
		return decide.Result{}, fmt.Errorf("%s %w; its model %s is %s", use, ErrPrivacy, name, model.Privacy)
	}
	if !model.IsDecision() {
		if len(req.Pictures) > 0 {
			return decide.Result{}, fmt.Errorf("model %s takes no pictures: it is a generation model (docs/spec/decision-models.md, decision 17)", name)
		}
		spec := Spec{Name: use, Model: name, Profile: Isolated, Instructions: decide.Instructions,
			Output: decide.Schema(req), Limits: Limits{MaxRounds: 1}}
		if mustBeLocal {
			spec.Privacy = config.PrivacyLocal
		}
		// The run takes its model's fallback itself; the caller takes none
		// after it (decision 7).
		out, err := r.Call(ctx, spec, decide.Prompt(req), cc)
		if err != nil {
			return decide.Result{}, fmt.Errorf("model %s: %w", name, err)
		}
		res, err := decide.ReadGenerated(out.Text, req)
		if err != nil {
			return decide.Result{}, fmt.Errorf("model %s: %w", name, err)
		}
		res.Model = out.Model
		r.log.Info("decision answered by a generation model", "use", use, "model", out.Model)
		return res, nil
	}
	asker, ok := client.(SystemOner)
	if !ok {
		return decide.Result{}, fmt.Errorf("model %s: its client asks no decisions", name)
	}
	body, err := decide.SystemOneBody(model.Model, req)
	if err != nil {
		return decide.Result{}, fmt.Errorf("model %s: %w", name, err)
	}
	release, err := r.acquire(ctx, name, model.Parallel)
	if err != nil {
		return decide.Result{}, err
	}
	raw, err := asker.SystemOne(ctx, body)
	release()
	if err != nil {
		return decide.Result{}, fmt.Errorf("model %s at %s: %w", name, model.BaseURL, err)
	}
	res, err := decide.ReadSystemOne(raw, req)
	if err != nil {
		return decide.Result{}, fmt.Errorf("model %s: %w", name, err)
	}
	if r.o.Used != nil && llm.Counted(ctx) {
		r.o.Used(ctx, name, llm.CallUsage{Model: model.Model, Prompt: res.InputTokens, Completion: res.OutputTokens, NoUsage: res.NoUsage})
	}
	return res, nil
}

// ErrNotGeneration: a model asked for a text that is a decision model, or
// none at all, where only a generation model will do.
var ErrNotGeneration = errors.New("not a generation model")

// generateSystem is what a model sees beside Home Assistant's instructions
// (docs/spec/generation-tasks.md, decision 3): no house, no memory, no
// tools.
const generateSystem = "You do a task for Home Assistant. Do what the instructions ask and answer only with the result."

// GenerateOn has the generation model name do Home Assistant's task
// (docs/spec/generation-tasks.md): one isolated run without tools, the
// instructions as its input; with a schema its answer is the checked JSON,
// else the text. ErrNotGeneration for a name that is no generation model.
func (r *Runtime) GenerateOn(ctx context.Context, name, instructions string, schema json.RawMessage, cc CallContext) (any, Result, error) {
	if m, ok := r.o.Config().Model(name); !ok || m.IsDecision() {
		return nil, Result{}, fmt.Errorf("model %q: %w", name, ErrNotGeneration)
	}
	spec := Spec{Name: "ha.generate", Model: name, Profile: Isolated, Instructions: generateSystem,
		Output: schema, Limits: Limits{MaxRounds: 1}}
	res, err := r.Call(ctx, spec, instructions, cc)
	if err != nil {
		return nil, res, err
	}
	if len(schema) == 0 {
		return res.Text, res, nil
	}
	var data any
	if err := json.Unmarshal([]byte(res.Text), &data); err != nil {
		// The run checked it against the schema; this does not happen.
		return nil, res, fmt.Errorf("%w: %w", ErrOutput, err)
	}
	return data, res, nil
}
