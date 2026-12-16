package usage

import (
	"bytes"
	"context"
	"crypto/ed25519"
	"encoding/json"
	"errors"
	"fmt"
	"hash/fnv"
	"io"
	"log/slog"
	"net/http"
	"regexp"
	"slices"
	"strconv"
	"strings"
	"sync"
	"time"

	"github.com/miraassist/mira-app/internal/clock"
	"github.com/miraassist/mira-app/internal/retry"
	"github.com/miraassist/mira-app/internal/store"
)

// URL is where the reports go (decision 17); usage_reports.url replaces it
// on the test stack.
const URL = "https://cloud.mira-assist.com/v1/usage"

const (
	// keepDays: a day older than this is dropped, not sent (decision 13).
	keepDays = 7
	// firstMinute and spreadMinutes: the daily moment lies between 01:00
	// and 05:00 local time, fixed per usage id.
	firstMinute   = 60
	spreadMinutes = 240
	dayLayout     = "2006-01-02"
)

// policy is the retry of a report or a forgetting (decision 14): after 1
// minute, doubling up to 1 hour; 25 attempts are about a day, after which the
// next day's moment takes it again.
func policy(c clock.Clock) retry.Policy {
	return retry.Policy{Attempts: 25, First: time.Minute, Max: time.Hour, Growth: retry.Exponential, Clock: c}
}

// Options are what a Reporter needs.
type Options struct {
	Store *store.Store
	// Clock is what the moment and the waits wait on; Loc the house's time
	// zone, which a day is counted in.
	Clock clock.Clock
	Loc   *time.Location
	Log   *slog.Logger
	// URL is the address of Mira Cloud's /v1/usage.
	URL string
	// Send is usage_reports.send at the start: nil while not asked.
	Send *bool
	// Save writes usage_reports.send into mira.yaml.
	Save func(ctx context.Context, on bool) error
	// Facts are the report's parts that are not counted; an error is a part
	// that cannot be read.
	Facts func(ctx context.Context) (Facts, error)
	// Client sends the requests; nil is a client with a bound of 30 s.
	Client *http.Client
	// UserAgent is sent with every request: Mira/<version>.
	UserAgent string
}

// Reporter counts the turns while the owner agrees and sends the finished
// days once a day. One loop (Run) sends and forgets; Count and Set may come
// from anywhere at the same time.
type Reporter struct {
	o Options
	// mu guards send, id and cancel; setMu keeps one change of the switch at
	// a time.
	mu    sync.Mutex
	setMu sync.Mutex
	send  *bool
	id    string
	// seed and key are the house's usage key (decision 22), id derived from
	// it.
	seed   string
	key    ed25519.PrivateKey
	cancel context.CancelFunc
	// wake tells the loop that the switch changed.
	wake chan struct{}
	// integration and musicAssistant are the versions the integration last
	// named, badVersion the last value refused (logged once).
	integration, musicAssistant, badVersion string
}

// version is what a version named by the integration may look like
// (decision 21).
var version = regexp.MustCompile(`^[0-9A-Za-z.+-]{1,40}$`)

// Versions takes the versions the integration names with its status call
// (decision 21): "" for one it did not name. A value that is no version is
// left out, with a log line once.
func (r *Reporter) Versions(integration, musicAssistant string) {
	check := func(name, v string) string {
		if v == "" || version.MatchString(v) {
			return v
		}
		cut := v
		if len(cut) > 40 {
			cut = cut[:40]
		}
		if r.badVersion != name+"="+v {
			r.badVersion = name + "=" + v
			r.o.Log.Warn("a version the integration named is no version; left out of the usage report", "field", name, "value", cut)
		}
		return ""
	}
	r.mu.Lock()
	defer r.mu.Unlock()
	r.integration, r.musicAssistant = check("integration", integration), check("music_assistant", musicAssistant)
}

// facts are the report's facts with the integration's versions.
func (r *Reporter) facts(ctx context.Context) (Facts, error) {
	f, err := r.o.Facts(ctx)
	if err != nil {
		return f, err
	}
	r.mu.Lock()
	f.Integration, f.MusicAssistant = r.integration, r.musicAssistant
	r.mu.Unlock()
	return f, nil
}

// New makes a Reporter; Start reads its state.
func New(o Options) *Reporter {
	if o.Clock == nil {
		o.Clock = clock.Real()
	}
	if o.Loc == nil {
		o.Loc = time.Local
	}
	if o.Client == nil {
		// real time: a bound of one request to Mira Cloud; no test waits for it
		o.Client = &http.Client{Timeout: 30 * time.Second}
	}
	if o.URL == "" {
		o.URL = URL
	}
	return &Reporter{o: o, send: o.Send, wake: make(chan struct{}, 1)}
}

// Start reads the usage id and key; agreed without them (mira.yaml written
// by hand, or a store that failed when the owner agreed), or with an id that
// is not its key's, it makes new ones.
func (r *Reporter) Start(ctx context.Context) error {
	id, err := r.o.Store.UsageID(ctx)
	if err != nil {
		return fmt.Errorf("read the usage id: %w", err)
	}
	seed, err := r.o.Store.UsageKey(ctx)
	if err != nil {
		return fmt.Errorf("read the usage key: %w", err)
	}
	key, keyErr := keyOf(seed)
	r.mu.Lock()
	on := r.send != nil && *r.send
	if keyErr == nil && IDOf(key.Public().(ed25519.PublicKey)) == id {
		r.id, r.seed, r.key = id, seed, key
	}
	ready := r.id != ""
	r.mu.Unlock()
	if on && !ready {
		if id != "" {
			r.o.Log.Info("the usage id has no key of its own; a new id and key are made", "error", keyErr)
		}
		return r.newID(ctx)
	}
	return nil
}

// newID makes and keeps a new usage key and the id derived from it
// (decisions 9, 22).
func (r *Reporter) newID(ctx context.Context) error {
	seed, err := newKey()
	if err != nil {
		return err
	}
	key, err := keyOf(seed)
	if err != nil {
		return err
	}
	id := IDOf(key.Public().(ed25519.PublicKey))
	if err := r.o.Store.SetUsage(ctx, id, seed); err != nil {
		return fmt.Errorf("keep the usage id and key: %w", err)
	}
	r.mu.Lock()
	r.id, r.seed, r.key = id, seed, key
	r.mu.Unlock()
	return nil
}

// on says whether the owner agreed.
func (r *Reporter) on() bool {
	r.mu.Lock()
	defer r.mu.Unlock()
	return r.send != nil && *r.send
}

// Count counts a turn that started at started and took took, while the
// owner agrees (decision 10). It never fails the turn: a write that fails is
// a warning.
func (r *Reporter) Count(ctx context.Context, src Source, started time.Time, took time.Duration, failed bool) {
	if !r.on() {
		return
	}
	names := []string{}
	switch src {
	case Satellite:
		names = append(names, countSatellite)
	case App:
		names = append(names, countApp)
	case Browser:
		names = append(names, countBrowser)
	case Telegram:
		names = append(names, countTelegram)
	}
	if failed {
		names = append(names, countFailed)
	}
	switch ms := took.Milliseconds(); {
	case ms < 1000:
		names = append(names, countLT1000)
	case ms < 2000:
		names = append(names, countLT2000)
	case ms < 4000:
		names = append(names, countLT4000)
	case ms < 8000:
		names = append(names, countLT8000)
	default:
		names = append(names, countMore)
	}
	day := started.In(r.o.Loc).Format(dayLayout)
	if err := r.o.Store.AddUsage(ctx, day, names...); err != nil {
		r.o.Log.Warn("usage count not kept", "day", day, "error", err)
	}
}

// Set is the owner's answer: agree or withdraw (decisions 8, 9, 15).
// mira.yaml is written first; when that fails nothing changes.
func (r *Reporter) Set(ctx context.Context, on bool) error {
	r.setMu.Lock()
	defer r.setMu.Unlock()
	if err := r.o.Save(ctx, on); err != nil {
		return err
	}
	r.mu.Lock()
	r.send = &on
	old, oldSeed := r.id, r.seed
	if !on {
		r.id, r.seed, r.key = "", "", nil
		if r.cancel != nil {
			r.cancel() // a report on its way for the old id stops
		}
	}
	r.mu.Unlock()
	defer r.poke()
	if on {
		if old != "" {
			return nil
		}
		if err := r.newID(ctx); err != nil {
			r.o.Log.Error("usage reports switched on without a usage id; the next start makes one", "error", err)
			return err
		}
		r.o.Log.Info("usage reports switched on")
		return nil
	}
	forget := ""
	if old != "" {
		forget = old + " " + r.o.Clock.Now().UTC().Format(time.RFC3339) + " " + oldSeed
	}
	if err := r.o.Store.StopUsage(ctx, forget); err != nil {
		r.o.Log.Error("usage reports switched off, but the counts and the usage id could not be deleted", "error", err)
		return err
	}
	r.o.Log.Info("usage reports switched off")
	return nil
}

func (r *Reporter) poke() {
	select {
	case r.wake <- struct{}{}:
	default:
	}
}

// View is what the page shows (decision 16).
type View struct {
	// Asked: the owner answered; Send: agreed.
	Asked bool `json:"asked"`
	Send  bool `json:"send"`
	// LastSent is when the last report went out, "" for none.
	LastSent string `json:"last_sent"`
	// Report is the report as it would go out now: today's counts so far.
	Report *Report `json:"report,omitempty"`
	Error  string  `json:"error,omitempty"`
}

// View reads what the page shows.
func (r *Reporter) View(ctx context.Context) View {
	r.mu.Lock()
	v := View{Asked: r.send != nil, Send: r.send != nil && *r.send}
	id := r.id
	r.mu.Unlock()
	// Before the owner agrees the report shows its form: no id, no counts.
	last, err := r.o.Store.UsageLast(ctx)
	if err != nil {
		v.Error = err.Error()
		return v
	}
	v.LastSent = last
	days, err := r.o.Store.UsageDays(ctx)
	if err != nil {
		v.Error = err.Error()
		return v
	}
	facts, err := r.facts(ctx)
	if err != nil {
		v.Error = err.Error()
		return v
	}
	today := r.o.Clock.Now().In(r.o.Loc).Format(dayLayout)
	rep := Build(id, today, days[today], facts)
	v.Report = &rep
	return v
}

// moment is the daily moment of id on the day of now (decision 13).
func (r *Reporter) moment(id string, now time.Time) time.Time {
	h := fnv.New32a()
	_, _ = h.Write([]byte(id))
	minute := firstMinute + int(h.Sum32()%spreadMinutes)
	local := now.In(r.o.Loc)
	return time.Date(local.Year(), local.Month(), local.Day(), 0, minute, 0, 0, r.o.Loc)
}

// Run is the loop: at the moment it sends the finished days and forgets a
// withdrawn id, then waits for the next moment or a change of the switch.
func (r *Reporter) Run(ctx context.Context) {
	for {
		// What changed before this round is read by it: an older wake-up
		// is spent.
		select {
		case <-r.wake:
		default:
		}
		r.forget(ctx)
		r.sendDue(ctx)
		if ctx.Err() != nil {
			return
		}
		var wait <-chan time.Time
		var t clock.Timer
		if next, ok := r.next(ctx); ok {
			t = r.o.Clock.NewTimer(r.o.Clock.Until(next))
			wait = t.C()
		}
		select {
		case <-ctx.Done():
		case <-r.wake:
		case <-wait:
		}
		if t != nil {
			t.Stop()
		}
	}
}

// next is when the loop has something to do again: tomorrow's moment of
// the usage id, or of an id still to forget; none without either.
func (r *Reporter) next(ctx context.Context) (time.Time, bool) {
	r.mu.Lock()
	id := r.id
	on := r.send != nil && *r.send
	r.mu.Unlock()
	if !on || id == "" {
		f, err := r.o.Store.UsageForget(ctx)
		if err != nil || f == "" {
			return time.Time{}, false
		}
		id, _, _ = strings.Cut(f, " ")
	}
	now := r.o.Clock.Now()
	m := r.moment(id, now)
	if !m.After(now) {
		m = r.moment(id, now.In(r.o.Loc).AddDate(0, 0, 1))
	}
	return m, true
}

// sendDue sends every finished day once today's moment has passed, oldest
// first; a day older than keepDays is dropped.
func (r *Reporter) sendDue(ctx context.Context) {
	r.mu.Lock()
	id := r.id
	on := r.send != nil && *r.send
	r.mu.Unlock()
	if !on || id == "" {
		return
	}
	now := r.o.Clock.Now()
	if now.Before(r.moment(id, now)) {
		return
	}
	days, err := r.o.Store.UsageDays(ctx)
	if err != nil {
		r.o.Log.Warn("usage report not built; the days wait for the next moment", "part", "counts", "error", err)
		return
	}
	local := now.In(r.o.Loc)
	today := local.Format(dayLayout)
	oldest := local.AddDate(0, 0, -keepDays).Format(dayLayout)
	var waiting []string
	for d := range days {
		if d < today {
			waiting = append(waiting, d)
		}
	}
	slices.Sort(waiting)
	for _, day := range waiting {
		if day < oldest {
			r.o.Log.Info("usage report too old, dropped", "day", day)
			r.drop(ctx, day)
			continue
		}
		if !r.sendDay(ctx, id, day, days[day]) {
			return
		}
	}
}

// sendDay sends one day's report with its retries; false when it is to wait
// for the next moment (the retries gave up, or the owner withdrew).
func (r *Reporter) sendDay(ctx context.Context, id, day string, counts map[string]int) bool {
	sctx, cancel := context.WithCancel(ctx)
	r.mu.Lock()
	if r.id != id {
		r.mu.Unlock()
		cancel()
		return false
	}
	r.cancel = cancel
	key := r.key
	r.mu.Unlock()
	if key == nil {
		r.o.Log.Warn("usage report not sent: no usage key; the next start makes one", "day", day)
		cancel()
		return false
	}
	defer func() {
		r.mu.Lock()
		r.cancel = nil
		r.mu.Unlock()
		cancel()
	}()
	facts, err := r.facts(ctx)
	if err != nil {
		r.o.Log.Warn("usage report not built; the day waits for the next moment", "part", "facts", "day", day, "error", err)
		return false
	}
	body, err := json.Marshal(Build(id, day, counts, facts))
	if err != nil {
		r.o.Log.Warn("usage report not built; the day waits for the next moment", "part", "report", "day", day, "error", err)
		return false
	}
	p := policy(r.o.Clock)
	err = retry.Do(sctx, p, func(ctx context.Context) error {
		return r.call(ctx, http.MethodPost, r.o.URL, body, key)
	}, func(attempt int, wait time.Duration, err error) {
		r.o.Log.Info("usage report not sent, retrying", "day", day, "attempt", attempt, "error", err, "next_in", wait)
	})
	switch {
	case err == nil:
		r.o.Log.Info("usage report sent", "day", day)
		r.drop(ctx, day)
		if err := r.o.Store.SetUsageLast(ctx, r.o.Clock.Now().UTC().Format(time.RFC3339)); err != nil {
			r.o.Log.Warn("usage report sent, but its time could not be kept", "day", day, "error", err)
		}
		return true
	case sctx.Err() != nil:
		return false
	case retry.Retryable(err):
		r.o.Log.Info("usage report not sent; the next moment tries again", "day", day, "error", err)
		return false
	default:
		r.o.Log.Warn("usage report refused; the day is dropped", "day", day, "error", err)
		r.drop(ctx, day)
		return true
	}
}

func (r *Reporter) drop(ctx context.Context, day string) {
	if err := r.o.Store.DeleteUsageDay(ctx, day); err != nil {
		r.o.Log.Warn("usage day could not be dropped; it is tried again at the next moment", "day", day, "error", err)
	}
}

// forget asks Mira Cloud to forget a withdrawn id (decision 15), for at most
// keepDays since the withdrawal.
func (r *Reporter) forget(ctx context.Context) {
	f, err := r.o.Store.UsageForget(ctx)
	if err != nil {
		r.o.Log.Warn("the usage id to forget could not be read; tried again at the next moment", "error", err)
		return
	}
	if f == "" {
		return
	}
	parts := strings.Fields(f)
	for len(parts) < 3 {
		parts = append(parts, "")
	}
	id, since := parts[0], parts[1]
	key, keyErr := keyOf(parts[2])
	at, err := time.Parse(time.RFC3339, since)
	if err != nil || keyErr != nil || r.o.Clock.Since(at) > keepDays*24*time.Hour {
		r.o.Log.Warn("usage id not forgotten at Mira Cloud", "id", id, "withdrawn", since)
		if err := r.o.Store.UsageForgotten(ctx); err != nil {
			r.o.Log.Warn("the usage id to forget could not be dropped", "error", err)
		}
		return
	}
	err = retry.Do(ctx, policy(r.o.Clock), func(ctx context.Context) error {
		err := r.call(ctx, http.MethodDelete, strings.TrimRight(r.o.URL, "/")+"/"+id, nil, key)
		var s statusError
		if errors.As(err, &s) && s.code == http.StatusNotFound {
			return nil // nothing to forget there
		}
		return err
	}, func(attempt int, wait time.Duration, err error) {
		r.o.Log.Info("usage id not forgotten yet, retrying", "attempt", attempt, "error", err, "next_in", wait)
	})
	if err != nil {
		if ctx.Err() == nil {
			r.o.Log.Info("usage id not forgotten yet; the next moment tries again", "error", err)
		}
		return
	}
	if err := r.o.Store.UsageForgotten(ctx); err != nil {
		r.o.Log.Warn("the usage id to forget could not be dropped", "error", err)
	}
	r.o.Log.Info("usage id forgotten at Mira Cloud")
}

// statusError is an answer of Mira Cloud that is no 2xx.
type statusError struct {
	code int
	body string
}

func (s statusError) Error() string {
	if s.body == "" {
		return fmt.Sprintf("HTTP %d", s.code)
	}
	return fmt.Sprintf("HTTP %d: %s", s.code, s.body)
}

// call makes one request, signed with key (decision 22), and classifies
// its error (docs/spec/retry.md): a lost connection, a timeout, 429 and 5xx
// are retryable, every other answer is fatal.
func (r *Reporter) call(ctx context.Context, method, url string, body []byte, key ed25519.PrivateKey) error {
	var rd io.Reader
	if body != nil {
		rd = bytes.NewReader(body)
	}
	req, err := http.NewRequestWithContext(ctx, method, url, rd)
	if err != nil {
		return retry.Fatal(fmt.Errorf("%s %s: %w", method, url, err))
	}
	jwt, err := sign(key, method, req.URL.Path, body, r.o.Clock.Now())
	if err != nil {
		return retry.Fatal(fmt.Errorf("%s %s: sign: %w", method, url, err))
	}
	req.Header.Set(HeaderUsage, jwt)
	if body != nil {
		req.Header.Set("Content-Type", "application/json")
	}
	req.Header.Set("User-Agent", r.o.UserAgent)
	resp, err := r.o.Client.Do(req)
	if err != nil {
		return retry.Transient(fmt.Errorf("%s %s: %w", method, url, err))
	}
	defer resp.Body.Close()
	if resp.StatusCode/100 == 2 {
		_, _ = io.Copy(io.Discard, resp.Body)
		return nil
	}
	start, _ := io.ReadAll(io.LimitReader(resp.Body, 200))
	s := statusError{code: resp.StatusCode, body: strings.TrimSpace(string(start))}
	switch {
	case resp.StatusCode == http.StatusTooManyRequests:
		if secs, err := strconv.Atoi(resp.Header.Get("Retry-After")); err == nil && secs >= 0 {
			return retry.After(s, time.Duration(secs)*time.Second)
		}
		return retry.Transient(s)
	case resp.StatusCode >= 500:
		return retry.Transient(s)
	default:
		return retry.Fatal(s)
	}
}
