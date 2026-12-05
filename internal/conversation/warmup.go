package conversation

import (
	"context"
	"errors"
	"time"

	"github.com/miraassist/mira-app/internal/config"
	"github.com/miraassist/mira-app/internal/prompt"
)

// RequestWarmup schedules a warmup of every slot. Calls while one is pending
// collapse into it; the reason of the first one is logged.
// WarmupStartup is the reason of the warmup at the start; other reasons are
// prefix changes.
const WarmupStartup = "startup"

func (e *Engine) RequestWarmup(reason string) {
	select {
	case e.warm <- reason:
	default:
	}
}

// RunWarmups serves RequestWarmup until ctx ends.
func (e *Engine) RunWarmups(ctx context.Context) error {
	for {
		select {
		case <-ctx.Done():
			return ctx.Err()
		case reason := <-e.warm:
			e.tel.RecordPrefixRebuild(ctx, reason)
			e.WarmupAll(ctx, reason)
		}
	}
}

// WarmupAll sends one warmup request per channel slot so the first real turn
// finds layers 1 to 5 in the KV cache. Each channel is warmed under its own
// lock so a warmup never interleaves with a turn on the same slot.
//
// Without pinned slots the server picks a slot by common prefix, and all
// channels share everything but the short style message. One warmup of the
// voice channel then covers the expensive part for all of them; three would
// only occupy the server (LM Studio: about 48 seconds each for a cold
// prompt of 9000 tokens) and evict each other's cache entries.
func (e *Engine) WarmupAll(ctx context.Context, reason string) {
	// Only local models that want it are warmed (warmup_on_start at the
	// start, warmup_on_prefix_change otherwise), for the channels whose
	// agent takes them. A warmup of a cloud model costs money and buys
	// nothing (docs/spec/models.md).
	var channels []config.Channel
	byModel := map[string]int{}
	for _, ch := range []config.Channel{config.ChannelVoice, config.ChannelTelegram, config.ChannelBackground} {
		name := e.cfg.ModelFor(config.ChannelAgent(ch))
		// A model with warm slots reads the new prompt into its spare slot
		// while it is free (docs/spec/warm-slot.md).
		if w := e.warmSlots(name); w != nil {
			w.Changed()
			continue
		}
		m, _ := e.cfg.Model(name)
		wants := m.WarmupOnPrefixChange
		if reason == WarmupStartup {
			wants = m.WarmupOnStart
		}
		if !wants || m.Privacy != config.PrivacyLocal {
			continue
		}
		// Without pinned slots one channel covers the others (see above).
		if len(m.PinSlots) == 0 && byModel[name] > 0 {
			continue
		}
		byModel[name]++
		channels = append(channels, ch)
	}
	for _, ch := range channels {
		if ctx.Err() != nil {
			return
		}
		if err := e.warmup(ctx, ch); err != nil {
			e.log.Warn("warmup failed", "channel", ch, "reason", reason, "error", err)
		}
	}
}

// Rewarm reads a local model's prompt in as at the start, after the model
// came back (docs/spec/models.md, When a local model comes back): with warm
// slots no slot counts as warm any more and the prompt is read into one;
// else the channels whose agent takes the model are warmed. Its error is
// for the caller, who logs it and decides whether to try again.
func (e *Engine) Rewarm(ctx context.Context, model string) error {
	if w := e.warmSlots(model); w != nil {
		e.servedMu.Lock()
		delete(e.served, model)
		e.servedMu.Unlock()
		w.Pending()
		return e.readWarmErr(model)
	}
	m, _ := e.cfg.Model(model)
	if m.Privacy != config.PrivacyLocal {
		return nil
	}
	var errs []error
	for _, ch := range []config.Channel{config.ChannelVoice, config.ChannelTelegram, config.ChannelBackground} {
		if e.cfg.ModelFor(config.ChannelAgent(ch)) != model {
			continue
		}
		if ctx.Err() != nil {
			return ctx.Err()
		}
		if err := e.warmup(ctx, ch); err != nil {
			errs = append(errs, err)
		}
		// Without pinned slots one channel covers the others (WarmupAll).
		if len(m.PinSlots) == 0 {
			break
		}
	}
	return errors.Join(errs...)
}

func (e *Engine) warmup(ctx context.Context, ch config.Channel) error {
	prefix, err := e.Prefix(ctx, ch)
	if err != nil {
		return err
	}
	built := prompt.WarmupRequest(prefix)
	req := e.chatRequest(ch, built.Messages, built)
	started := e.clock()
	client, model, name := e.modelFor(e.cfg.ModelFor(config.ChannelAgent(ch)))
	release, err := e.agents.Acquire(ctx, name, model)
	if err != nil {
		return err
	}
	defer release()
	e.log.Info("warming a slot", "channel", ch, "model", name, "prefix_hash", built.PrefixHash)
	if err := client.Warmup(ctx, req); err != nil {
		return err
	}
	e.log.Info("slot warmed", "channel", ch, "prefix_hash", built.PrefixHash, "took", e.clock().Sub(started).Round(time.Millisecond))
	return nil
}
