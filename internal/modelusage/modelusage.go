// Package modelusage adds up what Mira's model calls used, per local day and
// model entry (docs/spec/model-usage.md): a view for the owner on Mira's
// page, sent nowhere.
package modelusage

import (
	"cmp"
	"context"
	"log/slog"
	"slices"
	"sync"
	"time"

	"github.com/miraassist/mira-app/internal/clock"
	"github.com/miraassist/mira-app/internal/llm"
	"github.com/miraassist/mira-app/internal/store"
)

const (
	// keepDays: a day older than this is deleted (decision 7).
	keepDays  = 90
	dayLayout = "2006-01-02"
)

// Store is where the sums are kept.
type Store interface {
	AddModelUsage(ctx context.Context, day, entry, model string, u store.ModelUsage) error
	DeleteModelUsageBefore(ctx context.Context, day string) error
	ModelUsageSums(ctx context.Context, d store.ModelUsageDays) ([]store.ModelUsageSum, error)
}

// Counter counts the model calls.
type Counter struct {
	store Store
	clock clock.Clock
	loc   *time.Location
	log   *slog.Logger

	mu sync.Mutex
	// cleaned is the day the old days were last deleted on; "" since the
	// start.
	cleaned string
}

// New is a counter on the clock (nil: the real one) in the time zone loc.
func New(st Store, clk clock.Clock, loc *time.Location, log *slog.Logger) *Counter {
	return &Counter{store: st, clock: clock.Or(clk), loc: loc, log: log.With("component", "model-usage")}
}

// day is the local day n days from today.
func day(now time.Time, n int) string { return now.AddDate(0, 0, n).Format(dayLayout) }

// Count adds one answered call to its entry's day, the local day its answer
// came. It never fails the call: a write that fails is lost with a warning
// that names what it was. The caller having gone does not stop the write: the
// tokens are used.
func (c *Counter) Count(ctx context.Context, entry string, u llm.CallUsage) {
	ctx = context.WithoutCancel(ctx)
	now := c.clock.Now().In(c.loc)
	today := day(now, 0)
	c.clean(ctx, now, today)
	add := store.ModelUsage{Calls: 1, Prompt: int64(u.Prompt), Cached: int64(u.Cached), Completion: int64(u.Completion)}
	if u.NoUsage {
		add = store.ModelUsage{Calls: 1, NoUsage: 1}
	}
	if err := c.store.AddModelUsage(ctx, today, entry, u.Model, add); err != nil {
		c.log.Warn("a model call's usage is not counted, its tokens are missing in the sums; the next call is counted again",
			"entry", entry, "model", u.Model, "prompt_tokens", u.Prompt, "cached_tokens", u.Cached,
			"completion_tokens", u.Completion, "error", err)
	}
}

// clean deletes the days that are too old, on the first call of a day and
// the first since the start; a failure is tried again with the next call.
func (c *Counter) clean(ctx context.Context, now time.Time, today string) {
	c.mu.Lock()
	defer c.mu.Unlock()
	if c.cleaned == today {
		return
	}
	before := day(now, -keepDays)
	if err := c.store.DeleteModelUsageBefore(ctx, before); err != nil {
		c.log.Warn("old days of the model usage could not be deleted; tried again with the next model call",
			"before", before, "error", err)
		return
	}
	c.cleaned = today
}

// Sums are a range's sums.
type Sums struct {
	Calls      int64 `json:"calls"`
	Prompt     int64 `json:"prompt"`
	Cached     int64 `json:"cached"`
	Completion int64 `json:"completion"`
	// NoUsage are the calls whose answer named no usage; their tokens are
	// not in the sums.
	NoUsage int64 `json:"no_usage"`
}

// Entry is a model entry with the model it named, and what its calls used.
type Entry struct {
	Name  string `json:"name"`
	Model string `json:"model"`
	// Gone: mira.yaml has no such entry any more.
	Gone      bool `json:"gone"`
	Today     Sums `json:"today"`
	Yesterday Sums `json:"yesterday"`
	Last7     Sums `json:"last_7_days"`
	Last30    Sums `json:"last_30_days"`
}

// View is the model usage as the page shows it.
type View struct {
	Entries []Entry `json:"entries"`
}

// View sums today, yesterday, the last 7 and the last 30 days, each with
// today. entries are the model entries of mira.yaml in the page's order;
// those that are gone come last.
func (c *Counter) View(ctx context.Context, entries []string) (View, error) {
	now := c.clock.Now().In(c.loc)
	sums, err := c.store.ModelUsageSums(ctx, store.ModelUsageDays{Today: day(now, 0), Yesterday: day(now, -1),
		From7: day(now, -6), From30: day(now, -29)})
	if err != nil {
		return View{}, err
	}
	out := View{Entries: make([]Entry, 0, len(sums))}
	for _, s := range sums {
		out.Entries = append(out.Entries, Entry{Name: s.Entry, Model: s.Model, Gone: !slices.Contains(entries, s.Entry),
			Today: Sums(s.Today), Yesterday: Sums(s.Yesterday), Last7: Sums(s.Last7), Last30: Sums(s.Last30)})
	}
	place := func(e Entry) int {
		if e.Gone {
			return len(entries)
		}
		return slices.Index(entries, e.Name)
	}
	slices.SortStableFunc(out.Entries, func(a, b Entry) int { return cmp.Compare(place(a), place(b)) })
	return out, nil
}
