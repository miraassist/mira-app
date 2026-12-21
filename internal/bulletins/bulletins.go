// Package bulletins reads the bulletins the maintainer publishes on
// mira-assist.com once a day, checks them and tells which apply to the house:
// its versions of Mira's parts and the models it uses
// (docs/spec/bulletins.md).
package bulletins

import (
	"bytes"
	"context"
	"crypto/sha256"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"log/slog"
	"net/http"
	"net/url"
	"regexp"
	"slices"
	"strconv"
	"strings"
	"sync"
	"time"

	"github.com/miraassist/mira-app/internal/clock"
	"github.com/miraassist/mira-app/internal/ha/updates"
	"github.com/miraassist/mira-app/internal/retry"
)

// URL is where the bulletins are published (decision 1); bulletins.url in
// mira.yaml replaces it on the test stack (decision 17).
const URL = "https://mira-assist.com/bulletins.json"

// Every is the wait between two reads (decision 6).
const Every = 24 * time.Hour

// MaxSize is the largest file read (The format).
const MaxSize = 256 << 10

// Policy is the retry of a read: three attempts, waiting 1 and 2 minutes; a
// wait the server names is kept up to an hour (Errors).
var Policy = retry.Policy{Attempts: 3, First: time.Minute, Max: time.Hour, Growth: retry.Exponential}

// The kinds, tones and components a bulletin may name (The format).
var (
	Kinds      = []string{"release", "security", "model", "info"}
	Tones      = []string{"good", "warning", "info"}
	Components = []string{"service", "app", "integration", "fritz", "speaker_id"}
)

// ErrUnknown is a dismissal of a bulletin that does not apply; ErrSecurity
// one of a security bulletin, which stays until the version is fixed
// (step 7).
var (
	ErrUnknown  = errors.New("no such bulletin")
	ErrSecurity = errors.New("a security bulletin cannot be dismissed: it goes once the version it names is updated")
)

// strict is a release's version: X.Y.Z, with or without v (Comparing
// versions).
var strict = regexp.MustCompile(`^v?\d+\.\d+\.\d+$`)

// Condition is one entry of applies: a component with its versions, or a
// model.
type Condition struct {
	Component string `json:"component,omitempty"`
	From      string `json:"from,omitempty"`
	Below     string `json:"below,omitempty"`
	Model     string `json:"model,omitempty"`
	Host      string `json:"host,omitempty"`
	// Uses is true without it: who uses the model.
	Uses *bool `json:"uses,omitempty"`
}

// Bulletin is one checked bulletin.
type Bulletin struct {
	ID        string            `json:"id"`
	Kind      string            `json:"kind"`
	Tone      string            `json:"tone,omitempty"`
	Published string            `json:"published"`
	Until     string            `json:"until,omitempty"`
	Applies   []Condition       `json:"applies,omitempty"`
	Title     map[string]string `json:"title"`
	Text      map[string]string `json:"text"`
	Link      string            `json:"link,omitempty"`
}

// Model is a model entry of mira.yaml: its id and the host of its address.
type Model struct{ ID, Host string }

// House is what a bulletin is matched against: the versions by component
// ("" or missing: unknown, or the part does not run here) and the models.
type House struct {
	Versions map[string]string
	Models   []Model
}

// Shown is a bulletin as the page shows it, in one language.
type Shown struct {
	ID          string `json:"id"`
	Kind        string `json:"kind"`
	Tone        string `json:"tone"`
	Published   string `json:"published"`
	Title       string `json:"title"`
	Text        string `json:"text"`
	Link        string `json:"link,omitempty"`
	Dismissable bool   `json:"dismissable"`
}

// Options are the watch's. Version is the service's own, for the
// User-Agent; URL is URL unless the test stack names another.
type Options struct {
	Version string
	URL     string
	Client  *http.Client
	Clock   clock.Clock
	Log     *slog.Logger
	// Read, when set, is called after every read that ended, with an answer
	// or given up: speaker-id's version is read with it (step 5).
	Read func(ctx context.Context)
}

// Watch reads the bulletins at the start and every 24 hours and keeps the
// last good list in memory (steps 1 to 4).
type Watch struct {
	o    Options
	clk  clock.Clock
	log  *slog.Logger
	mu   sync.Mutex
	list []Bulletin
	read bool
	// seen is the hash of the last file checked: a file read again unchanged
	// does not log its bulletins' faults again.
	seen [32]byte
}

// New is a watch; Run starts it.
func New(o Options) *Watch {
	if o.URL == "" {
		o.URL = URL
	}
	if o.Client == nil {
		o.Client = &http.Client{Timeout: 15 * time.Second} // real time: a call to another server
	}
	w := &Watch{o: o, clk: clock.Or(o.Clock), log: o.Log}
	if w.log == nil {
		w.log = slog.New(slog.DiscardHandler)
	}
	return w
}

// Bulletins are the bulletins of the last good file; false before the first.
func (w *Watch) Bulletins() ([]Bulletin, bool) {
	w.mu.Lock()
	defer w.mu.Unlock()
	return w.list, w.read
}

// Run reads now and then every 24 hours after the last read ended, until
// ctx ends.
func (w *Watch) Run(ctx context.Context) {
	for {
		w.readOnce(ctx)
		if w.o.Read != nil && ctx.Err() == nil {
			w.o.Read(ctx)
		}
		select {
		case <-ctx.Done():
			return
		case <-w.clk.After(Every):
		}
	}
}

// readOnce is one read with its retries; a failure keeps the last list.
func (w *Watch) readOnce(ctx context.Context) {
	p := Policy
	p.Clock = w.clk
	var body []byte
	err := retry.Do(ctx, p, func(ctx context.Context) error {
		var err error
		body, err = w.fetch(ctx)
		return err
	}, retry.Warn(w.log, "reading the bulletins", p, "url", w.o.URL))
	if ctx.Err() != nil {
		return
	}
	var list []Bulletin
	if err == nil {
		sum := sha256.Sum256(body)
		w.mu.Lock()
		quiet := sum == w.seen
		w.mu.Unlock()
		logger := w.log
		if quiet {
			logger = slog.New(slog.DiscardHandler)
		}
		list, err = Parse(body, logger)
		if err != nil {
			err = fmt.Errorf("the file of %s: %w", w.o.URL, err)
		} else {
			w.mu.Lock()
			w.seen = sum
			w.mu.Unlock()
		}
	}
	if err != nil {
		w.log.Warn("could not read the bulletins; the last good ones stay, the next try is in 24 hours", "url", w.o.URL, "error", err)
		return
	}
	w.mu.Lock()
	w.list, w.read = list, true
	w.mu.Unlock()
	w.log.Info("bulletins read", "url", w.o.URL, "bulletins", len(list))
}

// fetch is one GET, classified for the retry (Errors).
func (w *Watch) fetch(ctx context.Context) ([]byte, error) {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, w.o.URL, nil)
	if err != nil {
		return nil, retry.Fatal(fmt.Errorf("the request to %s: %w", w.o.URL, err))
	}
	req.Header.Set("Accept", "application/json")
	req.Header.Set("User-Agent", "Mira/"+w.o.Version)
	resp, err := w.o.Client.Do(req)
	if err != nil {
		return nil, fmt.Errorf("GET %s: %w", w.o.URL, err)
	}
	defer func() { _ = resp.Body.Close() }()
	body, err := io.ReadAll(io.LimitReader(resp.Body, MaxSize+1))
	if err != nil {
		return nil, fmt.Errorf("reading the answer of %s: %w", w.o.URL, err)
	}
	if resp.StatusCode != http.StatusOK {
		err := fmt.Errorf("GET %s answered %d: %.200q", w.o.URL, resp.StatusCode, string(body))
		switch {
		case resp.StatusCode >= 500:
			return nil, err
		case resp.StatusCode == http.StatusTooManyRequests:
			if s, perr := strconv.Atoi(strings.TrimSpace(resp.Header.Get("Retry-After"))); perr == nil && s >= 0 {
				return nil, retry.After(err, time.Duration(s)*time.Second)
			}
			return nil, err
		}
		return nil, retry.Fatal(err)
	}
	if len(body) > MaxSize {
		return nil, retry.Fatal(fmt.Errorf("the answer of %s is larger than %d bytes", w.o.URL, MaxSize))
	}
	return body, nil
}

// Parse checks a file (step 3): a wrong file is an error; a wrong bulletin is
// left out, a foreign link dropped, each with a log line naming the id.
func Parse(body []byte, log *slog.Logger) ([]Bulletin, error) {
	var file struct {
		Schema    *int              `json:"schema"`
		Bulletins []json.RawMessage `json:"bulletins"`
	}
	dec := json.NewDecoder(bytes.NewReader(body))
	if err := dec.Decode(&file); err != nil {
		return nil, fmt.Errorf("it does not parse: %w (%.200q)", err, string(body))
	}
	if file.Schema == nil {
		return nil, fmt.Errorf("it has no schema (%.200q)", string(body))
	}
	if *file.Schema != 1 {
		return nil, fmt.Errorf("its schema is %d, this service reads 1", *file.Schema)
	}
	var out []Bulletin
	ids := map[string]bool{}
	for i, raw := range file.Bulletins {
		var b Bulletin
		if err := json.Unmarshal(raw, &b); err != nil {
			log.Warn("a bulletin does not parse; it is left out", "place", i, "error", err, "bulletin", fmt.Sprintf("%.200s", raw))
			continue
		}
		name := b.ID
		if name == "" {
			name = "#" + strconv.Itoa(i)
		}
		if ids[b.ID] && b.ID != "" {
			log.Warn("a bulletin's id is there twice; the later is left out", "id", name)
			continue
		}
		if !slices.Contains(Kinds, b.Kind) && b.Kind != "" || b.Tone != "" && !slices.Contains(Tones, b.Tone) {
			log.Info("a bulletin of a kind or tone this service does not know; it is left out", "id", name, "kind", b.Kind, "tone", b.Tone)
			continue
		}
		if field := b.fault(); field != "" {
			log.Warn("a bulletin is wrong; it is left out", "id", name, "field", field)
			continue
		}
		for _, c := range b.Applies {
			if c.Component != "" && !slices.Contains(Components, c.Component) {
				log.Info("a bulletin names a component this service does not know; that condition does not match", "id", name, "component", c.Component)
			}
		}
		if b.Link != "" && !LinkAllowed(b.Link) {
			log.Warn("a bulletin links to a host that is not allowed; it is shown without the link", "id", name, "link", b.Link)
			b.Link = ""
		}
		switch {
		case b.Kind == "security":
			b.Tone = "warning"
		case b.Tone == "":
			b.Tone = "info"
		}
		ids[b.ID] = true
		out = append(out, b)
	}
	return out, nil
}

// fault is the first required field missing or wrong, "" for none.
func (b Bulletin) fault() string {
	switch {
	case b.ID == "":
		return "id"
	case b.Kind == "":
		return "kind"
	case !isDate(b.Published):
		return "published"
	case b.Until != "" && !isDate(b.Until):
		return "until"
	case strings.TrimSpace(b.Title["en"]) == "":
		return "title.en"
	case strings.TrimSpace(b.Text["en"]) == "":
		return "text.en"
	}
	for i, c := range b.Applies {
		at := "applies[" + strconv.Itoa(i) + "]"
		switch {
		case c.Component != "" && c.Model != "", c.Component == "" && c.Model == "":
			return at + ": a component or a model"
		case c.From != "" && !strict.MatchString(c.From):
			return at + ".from"
		case c.Below != "" && !strict.MatchString(c.Below):
			return at + ".below"
		}
	}
	return ""
}

func isDate(s string) bool {
	_, err := time.Parse(time.DateOnly, s)
	return err == nil
}

// LinkAllowed says whether a link may be shown: https to mira-assist.com or
// to github.com/miraassist (decision 5).
func LinkAllowed(link string) bool {
	u, err := url.Parse(link)
	if err != nil || u.Scheme != "https" || u.User != nil {
		return false
	}
	switch strings.ToLower(u.Host) {
	case "mira-assist.com":
		return true
	case "github.com":
		return strings.HasPrefix(u.Path, "/miraassist/")
	}
	return false
}

// Matches says whether the bulletin applies to the house: one condition of
// applies, or every house without applies.
func (b Bulletin) Matches(h House) bool {
	if len(b.Applies) == 0 {
		return true
	}
	return slices.ContainsFunc(b.Applies, func(c Condition) bool { return c.matches(h) })
}

func (c Condition) matches(h House) bool {
	if c.Model != "" {
		used := slices.ContainsFunc(h.Models, func(m Model) bool {
			return m.ID == c.Model && (c.Host == "" || strings.EqualFold(m.Host, c.Host))
		})
		return used == (c.Uses == nil || *c.Uses)
	}
	if !slices.Contains(Components, c.Component) {
		return false
	}
	v := strings.TrimSpace(h.Versions[c.Component])
	if !strict.MatchString(v) {
		return false
	}
	if c.From != "" && updates.Older(v, c.From) {
		return false
	}
	return c.Below == "" || updates.Older(v, c.Below)
}

// Applying are the bulletins that apply to the house today, without those
// past until and those in dismissed, the newest first (step 6).
func Applying(list []Bulletin, h House, today time.Time, dismissed map[string]bool) []Bulletin {
	day := today.Format(time.DateOnly)
	var out []Bulletin
	for _, b := range list {
		if b.Until != "" && day >= b.Until || dismissed[b.ID] && b.Kind != "security" || !b.Matches(h) {
			continue
		}
		out = append(out, b)
	}
	slices.SortStableFunc(out, func(a, b Bulletin) int { return strings.Compare(b.Published, a.Published) })
	return out
}

// Show is the bulletins in the language: its text, or en where it has none.
func Show(list []Bulletin, lang string) []Shown {
	pick := func(m map[string]string) string {
		if s := strings.TrimSpace(m[lang]); s != "" {
			return s
		}
		return strings.TrimSpace(m["en"])
	}
	out := make([]Shown, 0, len(list))
	for _, b := range list {
		out = append(out, Shown{ID: b.ID, Kind: b.Kind, Tone: b.Tone, Published: b.Published, Title: pick(b.Title),
			Text: pick(b.Text), Link: b.Link, Dismissable: b.Kind != "security"})
	}
	return out
}

// HostOf is the host of a model's address, "" without one.
func HostOf(endpoint string) string {
	u, err := url.Parse(strings.TrimSpace(endpoint))
	if err != nil {
		return ""
	}
	return strings.ToLower(u.Hostname())
}
