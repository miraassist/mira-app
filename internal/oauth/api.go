package oauth

import (
	"bytes"
	"context"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"slices"
	"strings"
	"time"

	"github.com/miraassist/mira-app/internal/skills"
)

const (
	apiTimeout  = 20 * time.Second
	apiMaxBytes = 2 << 20
	// apiRedirects is how many redirects one call follows at most
	// (docs/spec/api-tools.md, decision 22).
	apiRedirects = 5
)

// Request makes one request of a skill's Starlark tool
// (docs/spec/api-tools.md): only to an address below one of the skill's api
// prefixes that allows the method, with the connection's token (for a skill
// without a login the token its prefix names from its settings, or none:
// decisions 8 and 20) and Mira's name (decision 16); the service's status
// and body (at most 2 MB). http is allowed as https (decision 21).
func (m *Manager) Request(ctx context.Context, skill, method, raw string, body []byte) (int, []byte, error) {
	u, err := url.Parse(strings.TrimSpace(raw))
	if err != nil || (u.Scheme != "http" && u.Scheme != "https") {
		return 0, nil, fmt.Errorf("%q is no http or https address", raw)
	}
	if !m.hasAPI(skill) {
		return 0, nil, fmt.Errorf("%s has no api section: its tools reach no address (%s %s)", skill, method, u.Redacted())
	}
	prefix, ok := m.allows(skill, method, u)
	if !ok {
		return 0, nil, fmt.Errorf("%s %s is not allowed for %s: see the skill's api section", method, u.Redacted(), skill)
	}
	var rd io.Reader
	if len(body) > 0 {
		rd = bytes.NewReader(body)
	}
	// real time: a bound of a call to the service's API; no test waits for it
	ctx, cancel := context.WithTimeout(ctx, apiTimeout)
	defer cancel()
	req, err := http.NewRequestWithContext(ctx, method, u.String(), rd)
	if err != nil {
		return 0, nil, err
	}
	if rd != nil {
		req.Header.Set("Content-Type", "application/json")
	}
	req.Header.Set("Accept", "application/json, text/plain;q=0.9, */*;q=0.5")
	req.Header.Set("User-Agent", m.agent)
	transport := m.http.Transport
	if m.logins[skill] != nil {
		transport = m.Transport(skill, m.http.Transport)
	} else if prefix.Token != "" {
		// A redirect keeps to the prefixes (below); Go's client drops the
		// header on one to another host as well.
		req.Header.Set("Authorization", "Bearer "+prefix.Token)
	}
	hc := &http.Client{Transport: transport, Jar: m.http.Jar, Timeout: m.http.Timeout,
		CheckRedirect: func(next *http.Request, via []*http.Request) error { return m.redirect(skill, next, via) }}
	resp, err := hc.Do(req)
	if err != nil {
		return 0, nil, err
	}
	defer resp.Body.Close()
	data, err := io.ReadAll(io.LimitReader(resp.Body, apiMaxBytes))
	if err != nil {
		return resp.StatusCode, nil, fmt.Errorf("reading the answer of %s %s: %w", method, u.Redacted(), err)
	}
	return resp.StatusCode, data, nil
}

// hasAPI reports whether the skill names any api prefix.
func (m *Manager) hasAPI(skill string) bool {
	if o := m.logins[skill]; o != nil {
		return len(o.API) > 0
	}
	return len(m.plain[skill]) > 0
}

// allows gives the api prefix of the skill that takes method at u: of its
// login, or its own for a skill without one.
func (m *Manager) allows(skill, method string, u *url.URL) (skills.APIPrefix, bool) {
	list := m.plain[skill]
	if o := m.logins[skill]; o != nil {
		list = o.API
	}
	for _, a := range list {
		if Below(u, a.URL) && slices.Contains(a.Methods, method) {
			return a, true
		}
	}
	return skills.APIPrefix{}, false
}

// redirect checks a redirect as the first request (docs/spec/api-tools.md,
// decision 22): the new address must be below a prefix of the skill that
// allows the method the request has now; a redirect from http to https at
// the same host, path and query counts as the http address. The error ends
// the call before anything is sent to next.
func (m *Manager) redirect(skill string, next *http.Request, via []*http.Request) error {
	status := 0
	if next.Response != nil {
		status = next.Response.StatusCode
	}
	if len(via) > apiRedirects {
		return fmt.Errorf("more than %d redirects for %s, the last %d to %s", apiRedirects, skill, status, next.URL.Redacted())
	}
	if _, ok := m.allows(skill, next.Method, next.URL); ok {
		return nil
	}
	if prev := via[len(via)-1].URL; upgrade(prev, next.URL) {
		if _, ok := m.allows(skill, next.Method, prev); ok {
			return nil
		}
	}
	return fmt.Errorf("%d to %s is not allowed for %s: see the skill's api section", status, next.URL.Redacted(), skill)
}

// upgrade reports whether next is prev over https: the same host, path and
// query, http before.
func upgrade(prev, next *url.URL) bool {
	return strings.EqualFold(prev.Scheme, "http") && strings.EqualFold(next.Scheme, "https") &&
		strings.EqualFold(prev.Hostname(), next.Hostname()) && prev.EscapedPath() == next.EscapedPath() &&
		prev.RawQuery == next.RawQuery
}
