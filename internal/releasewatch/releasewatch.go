// Package releasewatch reads the newest release of the Mira service from
// GitHub once a day, so that Home Assistant can show a newer service as an
// update (docs/spec/service-update.md).
package releasewatch

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"log/slog"
	"net/http"
	"regexp"
	"strconv"
	"strings"
	"sync"
	"time"

	"github.com/miraassist/mira-app/internal/clock"
	"github.com/miraassist/mira-app/internal/retry"
)

// LatestURL is GitHub's newest release of the service's repository: neither
// a draft nor a pre-release (decision 3).
const LatestURL = "https://api.github.com/repos/miraassist/mira-app/releases/latest"

// Every is the wait between two reads (decision 4).
const Every = 24 * time.Hour

// Policy is the retry of a read: three attempts, waiting 1 and 2 minutes; a
// wait GitHub names is kept up to an hour (Errors).
var Policy = retry.Policy{Attempts: 3, First: time.Minute, Max: time.Hour, Growth: retry.Exponential}

// version is a release's version, with or without its v.
var version = regexp.MustCompile(`^v?(\d+\.\d+\.\d+)$`)

// Releasable says whether the service's own version is a release's: a build
// that is none asks nothing (decision 6).
func Releasable(v string) bool { return version.MatchString(strings.TrimSpace(v)) }

// Release is the newest release: its version without the v, its name and
// its page.
type Release struct {
	Version, Title, URL string
}

// Options are the watch's: Version is the service's own (for the
// User-Agent).
type Options struct {
	Version string
	// URL is LatestURL; tests give their own.
	URL    string
	Client *http.Client
	Clock  clock.Clock
	Log    *slog.Logger
}

// Watch reads the newest release now and every 24 hours and keeps it in
// memory (step 3).
type Watch struct {
	o      Options
	clk    clock.Clock
	log    *slog.Logger
	mu     sync.Mutex
	latest *Release
}

// New is a watch; Run starts it.
func New(o Options) *Watch {
	if o.URL == "" {
		o.URL = LatestURL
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

// Latest is the newest release read so far; false before the first answer.
func (w *Watch) Latest() (Release, bool) {
	w.mu.Lock()
	defer w.mu.Unlock()
	if w.latest == nil {
		return Release{}, false
	}
	return *w.latest, true
}

// Run reads now and then every 24 hours after the last read ended, until
// ctx ends (steps 2 and 4).
func (w *Watch) Run(ctx context.Context) {
	for {
		w.read(ctx)
		select {
		case <-ctx.Done():
			return
		case <-w.clk.After(Every):
		}
	}
}

// read is one read with its retries; a failure keeps the last release.
func (w *Watch) read(ctx context.Context) {
	p := Policy
	p.Clock = w.clk
	var got Release
	err := retry.Do(ctx, p, func(ctx context.Context) error {
		var err error
		got, err = w.fetch(ctx)
		return err
	}, retry.Warn(w.log, "reading the newest Mira release", p, "url", w.o.URL))
	switch {
	case ctx.Err() != nil:
	case err != nil:
		w.log.Warn("could not read the newest Mira release; the last one known stays, the next try is in 24 hours",
			"url", w.o.URL, "error", err)
	default:
		w.mu.Lock()
		w.latest = &got
		w.mu.Unlock()
		w.log.Info("newest Mira release read", "version", got.Version, "running", w.o.Version)
	}
}

// fetch is one call to GitHub, classified for the retry (Errors).
func (w *Watch) fetch(ctx context.Context) (Release, error) {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, w.o.URL, nil)
	if err != nil {
		return Release{}, retry.Fatal(fmt.Errorf("the request to %s: %w", w.o.URL, err))
	}
	req.Header.Set("Accept", "application/vnd.github+json")
	req.Header.Set("User-Agent", "Mira/"+w.o.Version)
	resp, err := w.o.Client.Do(req)
	if err != nil {
		return Release{}, fmt.Errorf("GET %s: %w", w.o.URL, err)
	}
	defer func() { _ = resp.Body.Close() }()
	body, err := io.ReadAll(io.LimitReader(resp.Body, 1<<20))
	if err != nil {
		return Release{}, fmt.Errorf("reading the answer of %s: %w", w.o.URL, err)
	}
	if resp.StatusCode != http.StatusOK {
		err := fmt.Errorf("GET %s answered %d: %.200q", w.o.URL, resp.StatusCode, string(body))
		switch {
		case resp.StatusCode >= 500:
			return Release{}, err
		case resp.StatusCode == http.StatusTooManyRequests || resp.StatusCode == http.StatusForbidden:
			if wait, ok := w.named(resp.Header); ok {
				return Release{}, retry.After(err, wait)
			}
			if resp.StatusCode == http.StatusTooManyRequests {
				return Release{}, err
			}
		}
		return Release{}, retry.Fatal(err)
	}
	var r struct {
		Tag  string `json:"tag_name"`
		Name string `json:"name"`
		URL  string `json:"html_url"`
	}
	if err := json.Unmarshal(body, &r); err != nil {
		return Release{}, retry.Fatal(fmt.Errorf("the answer of %s does not parse: %w (%.200q)", w.o.URL, err, string(body)))
	}
	m := version.FindStringSubmatch(strings.TrimSpace(r.Tag))
	if m == nil {
		return Release{}, retry.Fatal(fmt.Errorf("the answer of %s has no version as tag_name: %.200q", w.o.URL, string(body)))
	}
	return Release{Version: m[1], Title: r.Name, URL: r.URL}, nil
}

// named is a wait GitHub names: Retry-After in seconds, else the time of
// x-ratelimit-reset (seconds since 1970) when x-ratelimit-remaining is 0.
func (w *Watch) named(h http.Header) (time.Duration, bool) {
	if s, err := strconv.Atoi(strings.TrimSpace(h.Get("Retry-After"))); err == nil && s >= 0 {
		return time.Duration(s) * time.Second, true
	}
	if strings.TrimSpace(h.Get("X-Ratelimit-Remaining")) != "0" {
		return 0, false
	}
	reset, err := strconv.ParseInt(strings.TrimSpace(h.Get("X-Ratelimit-Reset")), 10, 64)
	if err != nil {
		return 0, false
	}
	return max(w.clk.Until(time.Unix(reset, 0)), 0), true
}
