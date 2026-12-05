// Package modelwatch asks the warmed local models whether they answer and
// warms one again when it comes back (docs/spec/models.md, When a local
// model comes back). A model server reports nothing of its own, so asking is
// the last resort the design rules allow.
package modelwatch

import (
	"context"
	"fmt"
	"io"
	"log/slog"
	"net/http"
	"strings"
	"sync"
	"time"

	"github.com/miraassist/mira-app/internal/clock"
	"github.com/miraassist/mira-app/internal/config"
	"github.com/miraassist/mira-app/internal/llm"
	"github.com/miraassist/mira-app/internal/retry"
)

// Interval is how often a model is asked; Bound how long an answer may take.
const (
	Interval = 30 * time.Second
	Bound    = 5 * time.Second
)

// Model is a model to ask: its name in mira.yaml, its address and token.
type Model struct {
	Name, Endpoint, Token string
}

// Watched are the models of cfg that are asked: local and warmed.
func Watched(cfg config.Config) []Model {
	var out []Model
	for name, m := range cfg.Models {
		if m.Privacy != config.PrivacyLocal || !(m.WarmupOnStart || m.WarmupOnPrefixChange || m.WarmSlots) {
			continue
		}
		out = append(out, Model{Name: name, Endpoint: m.BaseURL, Token: m.APIKey})
	}
	return out
}

// Options are what a Watch needs.
type Options struct {
	Models []Model
	Clock  clock.Clock
	Client *http.Client
	Logger *slog.Logger
	// Warm reads the model's prompt in as at the start.
	Warm func(ctx context.Context, model string) error
}

type state struct {
	known, up bool
	downSince time.Time
	toWarm    bool
}

// Watch keeps whether each model answers.
type Watch struct {
	o     Options
	mu    sync.Mutex
	state map[string]*state
}

// New is a Watch of o.Models.
func New(o Options) *Watch {
	o.Clock = clock.Or(o.Clock)
	if o.Client == nil {
		o.Client = http.DefaultClient
	}
	if o.Logger == nil {
		o.Logger = slog.New(slog.DiscardHandler)
	}
	w := &Watch{o: o, state: map[string]*state{}}
	for _, m := range o.Models {
		w.state[m.Name] = &state{}
	}
	return w
}

// Run asks every Interval until ctx ends.
func (w *Watch) Run(ctx context.Context) error {
	if len(w.o.Models) == 0 {
		return nil
	}
	t := w.o.Clock.NewTicker(Interval)
	defer t.Stop()
	for {
		select {
		case <-ctx.Done():
			return ctx.Err()
		case <-t.C():
			w.Check(ctx)
		}
	}
}

// Check asks every model once and warms one that came back.
func (w *Watch) Check(ctx context.Context) {
	for _, m := range w.o.Models {
		if ctx.Err() != nil {
			return
		}
		err := w.ask(ctx, m)
		if ctx.Err() != nil {
			return
		}
		if err != nil {
			w.setDown(m, err)
			continue
		}
		if w.setUp(m) {
			w.warm(ctx, m)
		}
	}
}

// Down is a turn's finding that the model cannot be reached: it counts as
// down at once, so its return is caught by the next question. It never
// blocks on the questions.
func (w *Watch) Down(model string, err error) {
	for _, m := range w.o.Models {
		if m.Name == model {
			w.setDown(m, err)
		}
	}
}

func (w *Watch) setDown(m Model, err error) {
	w.mu.Lock()
	s := w.state[m.Name]
	first := !s.known || s.up
	s.known, s.up = true, false
	if first {
		s.downSince = w.o.Clock.Now()
	}
	w.mu.Unlock()
	if first {
		w.o.Logger.Warn("model not reachable", "model", m.Name, "endpoint", m.Endpoint, "error", err,
			"next", "asked again every "+Interval.String()+", warmed when it answers")
	}
}

// setUp notes an answer; it says whether the model is to be warmed.
func (w *Watch) setUp(m Model) bool {
	w.mu.Lock()
	s := w.state[m.Name]
	back := s.known && !s.up
	s.known, s.up = true, true
	if back {
		s.toWarm = true
	}
	toWarm := s.toWarm
	since := s.downSince
	w.mu.Unlock()
	if back {
		w.o.Logger.Info("model reachable again", "model", m.Name, "down_for", w.o.Clock.Since(since).Round(time.Second))
	}
	return toWarm
}

func (w *Watch) warm(ctx context.Context, m Model) {
	err := w.o.Warm(ctx, m.Name)
	if ctx.Err() != nil {
		return
	}
	again := err != nil && retry.Retryable(err)
	w.mu.Lock()
	w.state[m.Name].toWarm = again
	w.mu.Unlock()
	if err == nil {
		return
	}
	next := "warmed again when it is down and back again"
	if again {
		next = "tried again at the model's next answer"
	}
	w.o.Logger.Warn("warmup failed", "model", m.Name, "reason", "model back", "error", err, "next", next)
}

// ask is GET <endpoint>/models: nil for 200.
func (w *Watch) ask(ctx context.Context, m Model) error {
	u := strings.TrimRight(m.Endpoint, "/") + "/models"
	// real time: a bound of the model server's answer, not a time of the house
	cctx, cancel := context.WithTimeout(ctx, Bound)
	defer cancel()
	req, err := http.NewRequestWithContext(cctx, http.MethodGet, u, nil)
	if err != nil {
		return fmt.Errorf("GET %s: %w", u, err)
	}
	llm.SetAuth(req, m.Token)
	resp, err := w.o.Client.Do(req)
	if err != nil {
		return fmt.Errorf("GET %s: %w", u, err)
	}
	defer func() { _ = resp.Body.Close() }()
	_, _ = io.Copy(io.Discard, io.LimitReader(resp.Body, 1<<20))
	if resp.StatusCode != http.StatusOK {
		return fmt.Errorf("GET %s: status %d", u, resp.StatusCode)
	}
	return nil
}
