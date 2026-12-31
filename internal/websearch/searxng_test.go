package websearch

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"net/url"
	"strings"
	"sync"
	"testing"

	"github.com/miraassist/mira-app/internal/i18n"
	"github.com/miraassist/mira-app/internal/testsupport/logcap"
	"github.com/miraassist/mira-app/internal/tools"
)

// fake is a server that counts its requests and keeps the last one.
type fake struct {
	URL    string
	mu     sync.Mutex
	asked  int
	path   string
	query  url.Values
	header http.Header
}

func (f *fake) requests() int {
	f.mu.Lock()
	defer f.mu.Unlock()
	return f.asked
}

func fakeServer(t *testing.T, status int, body []byte) *fake {
	t.Helper()
	f := &fake{}
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		f.mu.Lock()
		f.asked++
		f.path, f.query, f.header = r.URL.Path, r.URL.Query(), r.Header.Clone()
		f.mu.Unlock()
		w.WriteHeader(status)
		w.Write(body)
	}))
	t.Cleanup(srv.Close)
	f.URL = srv.URL
	return f
}

// withSearXNG is a search with SearXNG at addr and a Bing that answers.
// Pages, on the loopback interface here, are not read.
func withSearXNG(t *testing.T, addr string) (*Search, *fake, *logcap.Lines) {
	t.Helper()
	bing := fakeServer(t, http.StatusOK, fixture(t, "bing.html"))
	log, lines := logcap.Logger()
	return New(Options{Lang: i18n.DE, SearXNG: addr, BingURL: bing.URL, DuckDuckGoURL: noBing(t), HTTP: noPages{}.client(), Logger: log}), bing, lines
}

// noPages answers the requests to the test's own servers and no others, so
// no test reads a hit's page from the internet.
type noPages struct{}

func (noPages) client() *http.Client { return &http.Client{Transport: noPages{}} }

func (noPages) RoundTrip(r *http.Request) (*http.Response, error) {
	if r.URL.Hostname() != "127.0.0.1" {
		return nil, errors.New("not read in a test")
	}
	return http.DefaultTransport.RoundTrip(r)
}

// bingAnswered checks that the search brought Bing's hits.
func bingAnswered(t *testing.T, s *Search, bing *fake) {
	t.Helper()
	if out := run(t, s, ToolSearch, `{"query":"Baumarkt Sonntag"}`); !strings.Contains(out, "Öffnungszeiten im Baumarkt") || bing.requests() != 1 {
		t.Errorf("Bing was asked %d times:\n%s", bing.requests(), out)
	}
}

// SX-01 With an address, SearXNG is asked and Bing is not
func TestSX01_WithAnAddressSearXNGIsAskedAndBingIsNot(t *testing.T) {
	sx := fakeServer(t, http.StatusOK, fixture(t, "searxng.json"))
	s, bing, _ := withSearXNG(t, sx.URL)
	out := run(t, s, ToolSearch, `{"query":"Home Assistant & Mira"}`)
	if sx.requests() != 1 || sx.path != "/search" || sx.query.Get("q") != "Home Assistant & Mira" || sx.query.Get("format") != "json" ||
		sx.query.Has("language") || !strings.HasPrefix(sx.header.Get("Accept-Language"), "de") {
		t.Errorf("asked %d times: %s %v %v", sx.requests(), sx.path, sx.query, sx.header)
	}
	if !strings.HasPrefix(out, "1. Home Assistant\n   https://www.home-assistant.io/\n   Use the official Home Assistant apps") ||
		!strings.Contains(out, "\n5. ") || strings.Contains(out, "\n6. ") {
		t.Errorf("hits:\n%s", out)
	}
	if bing.requests() != 0 {
		t.Errorf("Bing was asked %d times", bing.requests())
	}
}

// SX-02 Without an address everything stays as it is
func TestSX02_WithoutAnAddressBingIsAskedFirst(t *testing.T) {
	s, bing, lines := withSearXNG(t, "")
	bingAnswered(t, s, bing)
	if strings.Contains(lines.String(), "SearXNG") {
		t.Errorf("log:\n%s", lines)
	}
}

// SX-03 SearXNG cannot be reached
func TestSX03_SearXNGCannotBeReached(t *testing.T) {
	gone := httptest.NewServer(http.NotFoundHandler())
	gone.Close()
	s, bing, lines := withSearXNG(t, gone.URL)
	bingAnswered(t, s, bing)
	if lines.Line("SearXNG did not answer, asking Bing", "address="+gone.URL, "refused") == "" {
		t.Errorf("log:\n%s", lines)
	}
}

// SX-04 SearXNG refuses the request
func TestSX04_SearXNGRefusesTheRequest(t *testing.T) {
	for status, says := range map[int]string{403: "HTTP 403", 429: "HTTP 429", 500: "HTTP 500"} {
		sx := fakeServer(t, status, fixture(t, "searxng_403.html"))
		s, bing, lines := withSearXNG(t, sx.URL)
		bingAnswered(t, s, bing)
		if sx.requests() != 1 || lines.Line("asking Bing", "address="+sx.URL, says) == "" {
			t.Errorf("%d: SearXNG asked %d times, log:\n%s", status, sx.requests(), lines)
		}
	}
}

// SX-05 The answer is not SearXNG's
func TestSX05_TheAnswerIsNotSearXNGs(t *testing.T) {
	for body, says := range map[string]string{
		"<html><title>Router</title></html>": "Router",
		`{"state":"ok"}`:                     "state",
		`{"results":null}`:                   "null",
		`{"results":"none"}`:                 "none",
		"":                                   "(empty)",
	} {
		sx := fakeServer(t, http.StatusOK, []byte(body))
		s, bing, lines := withSearXNG(t, sx.URL)
		bingAnswered(t, s, bing)
		if lines.Line("asking Bing", "not an answer of SearXNG", says) == "" {
			t.Errorf("%q: log:\n%s", body, lines)
		}
	}
}

// SX-06 No hits count as no answer
func TestSX06_NoHitsCountAsNoAnswer(t *testing.T) {
	sx := fakeServer(t, http.StatusOK, fixture(t, "searxng_empty.json"))
	s, bing, lines := withSearXNG(t, sx.URL)
	bingAnswered(t, s, bing)
	if lines.Line("asking Bing", "bing (HTTP-Verbindungsfehler)", "duckduckgo (HTTP-Verbindungsfehler)") == "" {
		t.Errorf("log:\n%s", lines)
	}
	// Another form of the names is no reason to lose the line.
	if got := unresponsive(json.RawMessage(`["bing"]`)); len(got) != 1 || got[0] != `["bing"]` {
		t.Errorf("odd names: %v", got)
	}
}

// SX-07 One odd hit does not spoil the others
func TestSX07_OneOddHitDoesNotSpoilTheOthers(t *testing.T) {
	sx := fakeServer(t, http.StatusOK, []byte(`{"results":[
		{"title":"Ohne Adresse","content":"a"},
		{"title":7,"url":"https://example.org/7"},
		{"title":"Ohne Kurztext","url":"https://example.org/ohne"},
		{"title":"Leer","url":"https://example.org/leer","content":null}]}`))
	s, bing, lines := withSearXNG(t, sx.URL)
	results, err := s.Query(context.Background(), "x")
	if err != nil || len(results) != 2 || results[0] != (Result{Title: "Ohne Kurztext", URL: "https://example.org/ohne"}) ||
		results[1].Title != "Leer" || bing.requests() != 0 {
		t.Errorf("%+v %v, Bing asked %d times", results, err, bing.requests())
	}
	if lines.Line("left out", "count=2", "Ohne Adresse") == "" {
		t.Errorf("log:\n%s", lines)
	}
}

// SX-08 Pages in the home network stay closed
func TestSX08_PagesInTheHomeNetworkStayClosed(t *testing.T) {
	page := fakeServer(t, http.StatusOK, fixture(t, "page.html"))
	sx := fakeServer(t, http.StatusOK, []byte(`{"results":[{"title":"Im Heimnetz","url":"`+page.URL+`/"}]}`))
	// The search with its real clients: SearXNG is on the loopback interface.
	s := New(Options{Lang: i18n.DE, SearXNG: sx.URL, BingURL: noBing(t), DuckDuckGoURL: noBing(t)})
	if out := run(t, s, ToolSearch, `{"query":"x"}`); out != "1. Im Heimnetz\n   "+page.URL+"/" {
		t.Errorf("search:\n%s", out)
	}
	if out := run(t, s, ToolPage, `{"url":"`+page.URL+`/"}`); !strings.Contains(out, "eigenen Netz") {
		t.Errorf("page:\n%s", out)
	}
	if page.requests() != 0 {
		t.Errorf("the page was read %d times", page.requests())
	}
}

// SX-10 A turn broken off asks nobody else
func TestSX10_ATurnBrokenOffAsksNobodyElse(t *testing.T) {
	has, release := make(chan struct{}), make(chan struct{})
	sx := httptest.NewServer(http.HandlerFunc(func(http.ResponseWriter, *http.Request) {
		close(has)
		<-release
	}))
	t.Cleanup(sx.Close)
	t.Cleanup(func() { close(release) })
	s, bing, lines := withSearXNG(t, sx.URL)
	ctx, cancel := context.WithCancel(context.Background())
	done := make(chan error)
	go func() {
		_, err := s.Query(ctx, "x")
		done <- err
	}()
	<-has
	cancel()
	if err := <-done; !errors.Is(err, context.Canceled) || bing.requests() != 0 || strings.Contains(lines.String(), "asking Bing") {
		t.Errorf("%v, Bing asked %d times, log:\n%s", err, bing.requests(), lines)
	}
}

// SX-11 No source answers
func TestSX11_NoSourceAnswers(t *testing.T) {
	s := New(Options{Lang: i18n.DE, SearXNG: noBing(t), BingURL: noBing(t), DuckDuckGoURL: noBing(t), HTTP: http.DefaultClient})
	for _, tool := range s.Tools() {
		if tool.Name != ToolSearch {
			continue
		}
		_, err := tool.Run(context.Background(), tools.Invocation{Name: ToolSearch, Args: json.RawMessage(`{"query":"x"}`)})
		if err == nil || !strings.Contains(err.Error(), "Nicht aus dem Gedächtnis raten") {
			t.Errorf("tool error %v", err)
		}
	}
}
