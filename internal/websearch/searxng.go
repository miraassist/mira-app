package websearch

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net"
	"net/http"
	"net/url"
	"strings"
	"time"

	"github.com/miraassist/mira-app/internal/i18n"
)

// An own SearXNG server as the first source of the search
// (docs/spec/web-search.md, An own SearXNG server).

// searxngTime bounds a request to SearXNG, which itself waits 3 s for its
// search engines.
const searxngTime = 6 * time.Second

// ErrNoAddress: what was entered is no http or https address.
var ErrNoAddress = errors.New("not an address that starts with http:// or https://")

// ErrLogin: the address holds a user name or a password; it is never shown.
var ErrLogin = errors.New("an address with a user name or password is not supported")

// SearXNGAddress is an address as it was entered, tidied: its path is kept,
// a slash, /search and a query at its end are taken off. "" stays "".
func SearXNGAddress(raw string) (string, error) {
	raw = strings.TrimSpace(raw)
	if raw == "" {
		return "", nil
	}
	u, err := url.Parse(raw)
	usable := err == nil && (u.Scheme == "http" || u.Scheme == "https") && u.Hostname() != ""
	switch {
	// Also one that does not read as an address may hold a password.
	case usable && u.User != nil, !usable && strings.Contains(raw, "@"):
		return "", ErrLogin
	case !usable:
		return "", ErrNoAddress
	}
	u.RawQuery, u.ForceQuery, u.Fragment = "", false, ""
	addr := strings.TrimRight(u.String(), "/")
	return strings.TrimRight(strings.TrimSuffix(addr, "/search"), "/"), nil
}

// SearXNGError is an answer of SearXNG that brings no hits: Status is set
// when it was not 200, Body is the start of an answer that is not
// SearXNG's, and with neither it found nothing, Engines being the search
// engines it names as not answering.
type SearXNGError struct {
	Status  int
	Body    string
	Engines []string
}

func (e *SearXNGError) Error() string {
	switch {
	case e.Status != 0:
		return fmt.Sprintf("HTTP %d", e.Status)
	case e.Body != "":
		return fmt.Sprintf("not an answer of SearXNG: %q", e.Body)
	case len(e.Engines) > 0:
		return "no hits; search engines not answering: " + strings.Join(e.Engines, ", ")
	}
	return "no hits"
}

// newSearXNGClient is SearXNG's own client: unlike the one for web pages it
// may go into the home network, and it uses no proxy.
func newSearXNGClient() *http.Client {
	return &http.Client{Timeout: searxngTime,
		Transport: &http.Transport{DialContext: (&net.Dialer{Timeout: searxngTime}).DialContext}}
}

// TrySearXNG makes one search at a tidied address, as a search of Mira does,
// to see whether it brings hits.
func TrySearXNG(ctx context.Context, addr string, lang i18n.Lang) error {
	client := newSearXNGClient()
	defer client.CloseIdleConnections()
	_, _, err := askSearXNG(ctx, client, addr, "Home Assistant", lang)
	return err
}

// searXNG asks the server set for the search.
func (s *Search) searXNG(ctx context.Context, query string) ([]Result, error) {
	results, odd, err := askSearXNG(ctx, s.searxng, s.opts.SearXNG, query, s.opts.Lang)
	if len(odd) > 0 {
		s.log.Warn("web search: hits of SearXNG left out, they have no usable title or address",
			"address", s.opts.SearXNG, "count", len(odd), "first", cut(odd[0]))
	}
	return results, err
}

// askSearXNG is one search: up to five hits, and the hits before them that
// were left out. Without a hit err says why.
func askSearXNG(ctx context.Context, client *http.Client, addr, query string, lang i18n.Lang) (results []Result, odd []json.RawMessage, err error) {
	q := url.Values{"q": {query}, "format": {"json"}}
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, addr+"/search?"+q.Encode(), nil)
	if err != nil {
		return nil, nil, err
	}
	req.Header.Set("Accept", "application/json")
	// The header, not the parameter language: a language the owner has set
	// in SearXNG holds.
	req.Header.Set("Accept-Language", acceptLanguage(lang))
	resp, err := client.Do(req)
	if err != nil {
		// Without the request's address, which the caller names.
		var ue *url.Error
		if errors.As(err, &ue) {
			err = ue.Err
		}
		return nil, nil, err
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		return nil, nil, &SearXNGError{Status: resp.StatusCode}
	}
	body, err := io.ReadAll(io.LimitReader(resp.Body, maxPageBytes))
	if err != nil {
		return nil, nil, err
	}
	var answer struct {
		Results      *[]json.RawMessage `json:"results"`
		Unresponsive json.RawMessage    `json:"unresponsive_engines"`
	}
	if json.Unmarshal(body, &answer) != nil || answer.Results == nil {
		start := cut(body)
		if start == "" {
			start = "(empty)"
		}
		return nil, nil, &SearXNGError{Body: start}
	}
	for _, raw := range *answer.Results {
		var hit struct {
			Title   string `json:"title"`
			URL     string `json:"url"`
			Content string `json:"content"`
		}
		err := json.Unmarshal(raw, &hit)
		r := Result{Title: collapse(hit.Title), URL: strings.TrimSpace(hit.URL), Snippet: collapse(hit.Content)}
		if err != nil || r.Title == "" || !webAddress(r.URL) {
			odd = append(odd, raw)
			continue
		}
		if results = append(results, r); len(results) == maxResults {
			break
		}
	}
	if len(results) == 0 {
		return nil, odd, &SearXNGError{Engines: unresponsive(answer.Unresponsive)}
	}
	return results, odd, nil
}

func webAddress(raw string) bool {
	u, err := url.Parse(raw)
	return err == nil && checkScheme(u) == nil
}

// unresponsive reads SearXNG's pairs of a search engine and why it did not
// answer: "bing (timeout)". What has another form is named as it came.
func unresponsive(raw json.RawMessage) []string {
	if len(raw) == 0 || string(raw) == "null" {
		return nil
	}
	var pairs [][]string
	if json.Unmarshal(raw, &pairs) != nil {
		return []string{cut(raw)}
	}
	var out []string
	for _, p := range pairs {
		switch {
		case len(p) > 1:
			out = append(out, p[0]+" ("+strings.Join(p[1:], ", ")+")")
		case len(p) == 1:
			out = append(out, p[0])
		}
	}
	return out
}

// cut is the start of an answer, for the log.
func cut(b []byte) string {
	const max = 200
	r := []rune(collapse(strings.ToValidUTF8(string(b), "?")))
	if len(r) > max {
		return string(r[:max]) + " …"
	}
	return string(r)
}
