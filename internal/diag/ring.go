// Package diag is Mira's diagnostics (docs/spec/diagnostics.md): the ring of
// the warnings and errors since the start, the cleaning of texts for the
// diagnostics file, and the file itself.
package diag

import (
	"context"
	"fmt"
	"log/slog"
	"slices"
	"sync"
	"time"
)

// RingSize is how many warnings and errors the ring keeps (decision 6).
const RingSize = 500

// Line is one warning or error as it was logged.
type Line struct {
	Time   time.Time         `json:"time"`
	Level  string            `json:"level"`
	Msg    string            `json:"msg"`
	Fields map[string]string `json:"fields,omitempty"`
}

// Ring keeps the last RingSize warnings and errors since the start; Dropped
// counts those that went.
type Ring struct {
	mu      sync.Mutex
	lines   []Line
	next    int
	dropped int
}

// NewRing makes an empty ring.
func NewRing() *Ring { return &Ring{} }

func (r *Ring) add(l Line) {
	r.mu.Lock()
	defer r.mu.Unlock()
	if len(r.lines) < RingSize {
		r.lines = append(r.lines, l)
		return
	}
	r.lines[r.next] = l
	r.next = (r.next + 1) % RingSize
	r.dropped++
}

// Lines are the kept lines, newest first, and how many went before them.
func (r *Ring) Lines() ([]Line, int) {
	r.mu.Lock()
	defer r.mu.Unlock()
	out := make([]Line, 0, len(r.lines))
	out = append(out, r.lines[r.next:]...)
	out = append(out, r.lines[:r.next]...)
	slices.Reverse(out)
	return out, r.dropped
}

// Handler passes every record on to next and keeps the warnings and errors
// in the ring, with the attributes given to the logger before (With).
func (r *Ring) Handler(next slog.Handler) slog.Handler { return &handler{next: next, ring: r} }

type handler struct {
	next  slog.Handler
	ring  *Ring
	attrs []slog.Attr
	group string
}

func (h *handler) Enabled(ctx context.Context, l slog.Level) bool {
	return l >= slog.LevelWarn || h.next.Enabled(ctx, l)
}

func (h *handler) Handle(ctx context.Context, rec slog.Record) error {
	if rec.Level >= slog.LevelWarn {
		fields := map[string]string{}
		put := func(a slog.Attr) {
			key := a.Key
			if h.group != "" {
				key = h.group + "." + key
			}
			fields[key] = fmt.Sprint(a.Value.Resolve().Any())
		}
		for _, a := range h.attrs {
			put(a)
		}
		rec.Attrs(func(a slog.Attr) bool {
			put(a)
			return true
		})
		h.ring.add(Line{Time: rec.Time, Level: rec.Level.String(), Msg: rec.Message, Fields: fields})
	}
	if !h.next.Enabled(ctx, rec.Level) {
		return nil
	}
	return h.next.Handle(ctx, rec)
}

func (h *handler) WithAttrs(attrs []slog.Attr) slog.Handler {
	return &handler{next: h.next.WithAttrs(attrs), ring: h.ring, attrs: append(slices.Clone(h.attrs), attrs...), group: h.group}
}

func (h *handler) WithGroup(name string) slog.Handler {
	g := name
	if h.group != "" {
		g = h.group + "." + name
	}
	return &handler{next: h.next.WithGroup(name), ring: h.ring, attrs: h.attrs, group: g}
}
