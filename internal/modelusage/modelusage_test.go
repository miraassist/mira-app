package modelusage

import (
	"bytes"
	"context"
	"errors"
	"log/slog"
	"strings"
	"testing"
	"time"

	"github.com/miraassist/mira-app/internal/clock"
	"github.com/miraassist/mira-app/internal/llm"
	"github.com/miraassist/mira-app/internal/store"
	"github.com/miraassist/mira-app/internal/store/storetest"
)

var berlin = func() *time.Location {
	l, err := time.LoadLocation("Europe/Berlin")
	if err != nil {
		panic(err)
	}
	return l
}()

// noon is a fixed local time.
var noon = time.Date(2026, 12, 18, 12, 0, 0, 0, berlin)

func counter(t testing.TB, clk *clock.Fake) (*Counter, *store.Store, *bytes.Buffer) {
	t.Helper()
	st, err := store.Open(context.Background(), store.Options{Path: storetest.Path(t), Clock: clk.Now})
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { st.Close() })
	var log bytes.Buffer
	return New(st, clk, berlin, slog.New(slog.NewTextHandler(&log, nil))), st, &log
}

func view(t *testing.T, c *Counter, entries ...string) []Entry {
	t.Helper()
	v, err := c.View(context.Background(), entries)
	if err != nil {
		t.Fatal(err)
	}
	return v.Entries
}

// add puts a day's usage n days ago into the store.
func add(t *testing.T, st *store.Store, daysAgo int, entry string, calls int64) {
	t.Helper()
	if err := st.AddModelUsage(context.Background(), day(noon, -daysAgo), entry, "m", store.ModelUsage{Calls: calls, Prompt: 10 * calls}); err != nil {
		t.Fatal(err)
	}
}

// TU-05 Days older than 90 are deleted on the first call of a new day, and
// on the first since the start; not with every call.
func TestTU05_DaysOlderThan90AreDeletedOnTheFirstCallOfANewDay(t *testing.T) {
	clk := clock.NewFake(noon)
	c, st, _ := counter(t, clk)
	left := func(daysAgo int) bool {
		sums, err := st.ModelUsageSums(context.Background(), store.ModelUsageDays{Today: day(noon, 0), From30: day(noon, -200)})
		if err != nil {
			t.Fatal(err)
		}
		for _, s := range sums {
			if s.Entry == day(noon, -daysAgo) {
				return true
			}
		}
		return false
	}
	put := func(daysAgo int) { add(t, st, daysAgo, day(noon, -daysAgo), 1) } // the entry names its day
	put(91)
	put(89)
	c.Count(context.Background(), "main", llm.CallUsage{Model: "m", Prompt: 1})
	if left(91) || !left(89) {
		t.Errorf("91 days ago is there: %v, 89 days ago: %v", left(91), left(89))
	}
	put(91)
	c.Count(context.Background(), "main", llm.CallUsage{Model: "m", Prompt: 1})
	if !left(91) {
		t.Error("deleted again on the same day")
	}
	clk.Set(noon.AddDate(0, 0, 1))
	c.Count(context.Background(), "main", llm.CallUsage{Model: "m", Prompt: 1})
	if left(91) {
		t.Error("not deleted on the next day")
	}
}

// broken is a database that refuses.
type broken struct{ add, clean bool }

func (b *broken) AddModelUsage(context.Context, string, string, string, store.ModelUsage) error {
	if b.add {
		return errors.New("database is locked")
	}
	return nil
}

func (b *broken) DeleteModelUsageBefore(context.Context, string) error {
	if b.clean {
		return errors.New("disk is full")
	}
	return nil
}

func (b *broken) ModelUsageSums(context.Context, store.ModelUsageDays) ([]store.ModelUsageSum, error) {
	return nil, errors.New("database is locked")
}

// TU-07 (the trace) A write that fails names the entry, the model and the
// lost tokens; deleting that fails is tried again with the next call.
func TestTU07_AWriteThatFailsLeavesATrace(t *testing.T) {
	var log bytes.Buffer
	b := &broken{add: true, clean: true}
	c := New(b, clock.NewFake(noon), berlin, slog.New(slog.NewTextHandler(&log, nil)))
	c.Count(context.Background(), "main", llm.CallUsage{Model: "gemini-3.5-flash", Prompt: 1000, Cached: 800, Completion: 50})
	for _, want := range []string{"level=WARN", "entry=main", "model=gemini-3.5-flash", "prompt_tokens=1000", "cached_tokens=800",
		"completion_tokens=50", "database is locked", "disk is full"} {
		if !strings.Contains(log.String(), want) {
			t.Errorf("the log lacks %s: %s", want, log.String())
		}
	}
	if c.cleaned != "" {
		t.Error("a failed deletion counts as done")
	}
	b.clean = false
	c.Count(context.Background(), "main", llm.CallUsage{Model: "m"})
	if c.cleaned != day(noon, 0) {
		t.Errorf("not tried again: %q", c.cleaned)
	}
	if _, err := c.View(context.Background(), nil); err == nil {
		t.Error("a failing read gives an empty view")
	}
}

// TU-08 (the sums) Today, yesterday, 7 and 30 days, each with today; an
// entry no longer in mira.yaml is gone and last; one without a call in 30
// days is not there.
func TestTU08_TheSumsOfTheRanges(t *testing.T) {
	c, st, _ := counter(t, clock.NewFake(noon))
	for ago, calls := range map[int]int64{0: 1, 1: 2, 5: 4, 6: 8, 7: 16, 20: 32, 29: 64, 30: 128} {
		add(t, st, ago, "main", calls)
	}
	add(t, st, 3, "alt", 1)
	add(t, st, 3, "smart", 1)
	add(t, st, 40, "lite", 1)
	got := view(t, c, "main", "smart", "lite")
	if len(got) != 3 || got[0].Name != "main" || got[1].Name != "smart" || got[2].Name != "alt" || got[0].Gone || !got[2].Gone {
		t.Fatalf("entries %+v", got)
	}
	m := got[0]
	if m.Today.Calls != 1 || m.Yesterday.Calls != 2 || m.Last7.Calls != 1+2+4+8 || m.Last30.Calls != 127 || m.Last30.Prompt != 1270 {
		t.Errorf("main %+v", m)
	}
}

// BenchmarkCount is what a model call pays for being counted (the spec's
// "What it costs").
func BenchmarkCount(b *testing.B) {
	c, _, _ := counter(b, clock.NewFake(noon))
	for b.Loop() {
		c.Count(context.Background(), "main", llm.CallUsage{Model: "m", Prompt: 1000, Cached: 800, Completion: 50})
	}
}
