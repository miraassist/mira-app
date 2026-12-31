package main

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync/atomic"
	"testing"

	"github.com/miraassist/mira-app/internal/config"
	"github.com/miraassist/mira-app/internal/i18n"
	"github.com/miraassist/mira-app/internal/tools"
	"github.com/miraassist/mira-app/internal/ui"
	"github.com/miraassist/mira-app/internal/websearch"
)

// searxngHit is an answer whose one hit lies in the home network, so no test
// reads a page from the internet.
const searxngHit = `{"results":[{"title":"Treffer","url":"http://127.0.0.1:1/","content":"Text"}]}`

func fakeSearXNG(t *testing.T, path string, status int, body string) (addr string, asked *atomic.Int32) {
	t.Helper()
	asked = &atomic.Int32{}
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		asked.Add(1)
		if r.URL.Path != path+"/search" || r.URL.Query().Get("format") != "json" {
			http.NotFound(w, r)
			return
		}
		w.WriteHeader(status)
		w.Write([]byte(body))
	}))
	t.Cleanup(srv.Close)
	return srv.URL + path, asked
}

// SX-09 The switch in Home Assistant keeps the address
func TestSX09_TheSwitchInHomeAssistantKeepsTheAddress(t *testing.T) {
	addr, asked := fakeSearXNG(t, "", http.StatusOK, searxngHit)
	a, u, path := sectionsApp(t)
	e := a.editor().(*editor)
	ctx := context.Background()
	if err := e.SaveSearXNG(ctx, ui.SearXNGEdit{URL: addr}); err != nil {
		t.Fatal(err)
	}
	cfg, err := config.Load(path)
	if err != nil {
		t.Fatal(err)
	}
	// Mira started with the address
	a.cfg.SearXNG, a.live = cfg.SearXNG, cfg
	reg := tools.NewRegistry(nil, a.webSearch().Tools()...)
	if err := u.SetSections(ctx, map[string]json.RawMessage{"web_search": json.RawMessage(`{"enabled":false}`)}); err != nil {
		t.Fatal(err)
	}
	if _, ok := reg.Lookup(websearch.ToolSearch); ok {
		t.Error("switched off, web_search is still there")
	}
	if err := u.SetSections(ctx, map[string]json.RawMessage{"web_search": json.RawMessage(`{"enabled":true}`)}); err != nil {
		t.Fatal(err)
	}
	if got := e.State(ctx).SearXNG.URL; got != addr {
		t.Errorf("the file has %q", got)
	}
	before := asked.Load()
	out, _, err := reg.Execute(ctx, tools.Invocation{Name: websearch.ToolSearch, Args: json.RawMessage(`{"query":"x"}`)})
	if err != nil || !strings.Contains(out, "Treffer") || asked.Load() != before+1 {
		t.Errorf("%q %v, asked %d times", out, err, asked.Load()-before)
	}
}

// SX-20 An address that works is saved
func TestSX20_AnAddressThatWorksIsSaved(t *testing.T) {
	addr, asked := fakeSearXNG(t, "", http.StatusOK, searxngHit)
	_, e, path := editApp(t)
	ctx := context.Background()
	if err := e.SaveSearXNG(ctx, ui.SearXNGEdit{URL: " " + addr + " "}); err != nil {
		t.Fatal(err)
	}
	if out := read(t, path); !strings.Contains(out, "searxng:\n  url: "+addr+"\n") || !strings.Contains(out, "# test house") {
		t.Errorf("file:\n%s", out)
	}
	if st := e.State(ctx); st.SearXNG.URL != addr || !st.RestartNeeded || asked.Load() != 1 {
		t.Errorf("state %+v, restart %v, asked %d times", st.SearXNG, st.RestartNeeded, asked.Load())
	}
	if cfg, err := config.Load(path); err != nil || cfg.SearXNG.URL != addr {
		t.Errorf("loaded %q %v", cfg.SearXNG.URL, err)
	}
}

// refusedSearXNG enters an address that must not be saved and checks what
// the page says.
func refusedSearXNG(t *testing.T, ctx context.Context, entered string, says ...string) {
	t.Helper()
	_, e, path := editApp(t)
	before := read(t, path)
	err := e.SaveSearXNG(ctx, ui.SearXNGEdit{URL: entered})
	if err == nil {
		t.Errorf("%q was saved", entered)
		return
	}
	for _, s := range says {
		if !strings.Contains(err.Error(), s) {
			t.Errorf("%q: %q lacks %q", entered, err, s)
		}
	}
	if read(t, path) != before || e.State(ctx).RestartNeeded {
		t.Errorf("%q: mira.yaml changed", entered)
	}
}

// SX-21 SearXNG that gives no JSON is not saved
func TestSX21_SearXNGThatGivesNoJSONIsNotSaved(t *testing.T) {
	addr, _ := fakeSearXNG(t, "", http.StatusForbidden, "<h1>Forbidden</h1>")
	refusedSearXNG(t, context.Background(), addr, "settings.yml", "formats zusätzlich json", "nicht gespeichert")
	// In the page's language.
	refusedSearXNG(t, i18n.WithLang(context.Background(), i18n.EN), addr, "add json under search → formats", "The address is not saved.")
}

// SX-22 Every other failed try names its reason and saves nothing
func TestSX22_EveryOtherFailedTryNamesItsReason(t *testing.T) {
	ctx := context.Background()
	gone := httptest.NewServer(http.NotFoundHandler())
	gone.Close()
	refusedSearXNG(t, ctx, gone.URL, "Unter "+gone.URL+" antwortet nichts", "refused", "nicht gespeichert")
	for body, c := range map[string]struct {
		status int
		says   string
	}{
		"slow down": {http.StatusTooManyRequests, "limiter"},
		"broken":    {http.StatusInternalServerError, "kein SearXNG (HTTP 500)"},
		"<html>":    {http.StatusOK, "kein SearXNG (HTTP 200)"},
		`{"results":[],"unresponsive_engines":[["bing","timeout"]]}`: {http.StatusOK, "nichts gefunden. Diese Suchmaschinen antworten ihm nicht: bing (timeout)."},
	} {
		addr, asked := fakeSearXNG(t, "", c.status, body)
		refusedSearXNG(t, ctx, addr, c.says, "nicht gespeichert")
		if asked.Load() != 1 {
			t.Errorf("%s: asked %d times", body, asked.Load())
		}
	}
}

// SX-23 What is no usable address is refused without a request
func TestSX23_WhatIsNoUsableAddressIsRefusedWithoutARequest(t *testing.T) {
	ctx := context.Background()
	addr, asked := fakeSearXNG(t, "", http.StatusOK, searxngHit)
	host := strings.TrimPrefix(addr, "http://")
	for _, entered := range []string{"", "searxng", "ftp://192.168.1.20", host, "http://"} {
		refusedSearXNG(t, ctx, entered, "Das ist keine Adresse", "nicht gespeichert")
	}
	for _, entered := range []string{"http://anna:geheim@" + host, "anna:geheim@" + host} {
		refusedSearXNG(t, ctx, entered, "Benutzername oder Passwort", "nicht gespeichert")
	}
	if asked.Load() != 0 {
		t.Errorf("asked %d times", asked.Load())
	}
	// Written into mira.yaml by hand it is a problem that does not show the
	// password, and the search goes without SearXNG.
	a, _, _ := editApp(t)
	if _, ok := a.searxngProblem(); ok {
		t.Error("a problem without an address")
	}
	a.cfg.SearXNG.URL = "http://anna:geheim@" + host
	p, ok := a.searxngProblem()
	if !ok || !strings.Contains(p.Text, "Benutzername oder Passwort") || strings.Contains(p.Text, "geheim") {
		t.Errorf("problem %+v", p)
	}
	for _, raw := range []string{"http://anna:geheim@" + host, "anna:geheim@" + host, "http://anna:geh eim@" + host} {
		if got := shownSearXNG(raw); got != "" {
			t.Errorf("shown: %q", got)
		}
	}
}

// SX-24 The end of the address is tidied, its path is kept
func TestSX24_TheEndOfTheAddressIsTidiedItsPathIsKept(t *testing.T) {
	addr, _ := fakeSearXNG(t, "/searxng", http.StatusOK, searxngHit)
	for _, end := range []string{"", "/", "/search", "/search/", "/search?q=test"} {
		_, e, _ := editApp(t)
		if err := e.SaveSearXNG(context.Background(), ui.SearXNGEdit{URL: addr + end}); err != nil {
			t.Errorf("%q: %v", end, err)
		}
		if got := e.State(context.Background()).SearXNG.URL; got != addr {
			t.Errorf("%q: saved %q", end, got)
		}
	}
}

// SX-25 Removing the address
func TestSX25_RemovingTheAddress(t *testing.T) {
	addr, _ := fakeSearXNG(t, "", http.StatusOK, searxngHit)
	_, e, path := editApp(t)
	ctx := context.Background()
	if err := e.SaveSearXNG(ctx, ui.SearXNGEdit{URL: addr}); err != nil {
		t.Fatal(err)
	}
	if err := e.SaveSearXNG(ctx, ui.SearXNGEdit{Remove: true}); err != nil {
		t.Fatal(err)
	}
	if out := read(t, path); strings.Contains(out, "searxng") || e.State(ctx).SearXNG.URL != "" {
		t.Errorf("file:\n%s", out)
	}
	// Without an address Bing is asked first: SX-02.
	if cfg, err := config.Load(path); err != nil || cfg.SearXNG.URL != "" {
		t.Errorf("loaded %q %v", cfg.SearXNG.URL, err)
	}
}
