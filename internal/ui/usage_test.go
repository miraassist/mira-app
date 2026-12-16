package ui

import (
	"context"
	"net/http/httptest"
	"strings"
	"sync"
	"testing"

	"github.com/miraassist/mira-app/internal/usage"
)

// fakeUsage is the usage reports' switch as the page sees it.
type fakeUsage struct {
	mu   sync.Mutex
	view usage.View
	set  []bool
}

func (f *fakeUsage) View(context.Context) usage.View {
	f.mu.Lock()
	defer f.mu.Unlock()
	return f.view
}

func (f *fakeUsage) Set(_ context.Context, on bool) error {
	f.mu.Lock()
	defer f.mu.Unlock()
	f.set = append(f.set, on)
	f.view.Asked, f.view.Send = true, on
	return nil
}

func usageServer(t *testing.T, u *fakeUsage) *httptest.Server {
	t.Helper()
	srv := httptest.NewServer(New(Options{Token: "secret", Usage: u}))
	t.Cleanup(srv.Close)
	return srv
}

// UR-11 (the page's part) Admins are asked once on the start page
func TestUR11_AdminsAreAskedOnceOnTheStartPage(t *testing.T) {
	u := &fakeUsage{view: usage.View{Report: &usage.Report{Schema: 1}}}
	srv := usageServer(t, u)
	// An admin reads that nobody answered yet; a user who is no admin
	// neither reads nor answers.
	if code, body := asHA(t, srv, "GET", "/v1/ui/usage", "u-admin", true, ""); code != 200 || !strings.Contains(body, `"asked":false`) {
		t.Errorf("admin: %d %s", code, body)
	}
	for _, m := range []string{"GET", "PUT"} {
		if code, _ := asHA(t, srv, m, "/v1/ui/usage", "u-anna", false, `{"send":true}`); code != 403 {
			t.Errorf("%s for a user who is no admin: %d", m, code)
		}
	}
	// When the admin chooses "Nein", the answer is kept and the card goes.
	if code, body := asHA(t, srv, "PUT", "/v1/ui/usage", "u-admin", true, `{"send":false}`); code != 200 || !strings.Contains(body, `"asked":true`) {
		t.Errorf("answer: %d %s", code, body)
	}
	if len(u.set) != 1 || u.set[0] {
		t.Errorf("set %v", u.set)
	}
	if code, _ := asHA(t, srv, "PUT", "/v1/ui/usage", "u-admin", true, `not json`); code != 400 {
		t.Errorf("a body that does not read: %d", code)
	}
	// The start page asks admins only, until it is answered.
	_, app := call(t, srv, "GET", "/ui/js/app.js", "", "")
	for _, want := range []string{`if (isAdmin) {
      // The usage reports`, `if (!u || u.asked) return nothing;`, `T.usage_ask`, `answer(true)}>${T.usage_yes}`, `answer(false)}>${T.usage_no}`} {
		if !strings.Contains(app, want) {
			t.Errorf("the start page has no %s", want)
		}
	}
}

// UR-12 The switch shows what is sent
func TestUR12_TheSwitchShowsWhatIsSent(t *testing.T) {
	ha := "2026.12.1"
	u := &fakeUsage{view: usage.View{Asked: true, Send: true, LastSent: "2026-12-15T03:17:00Z",
		Report: &usage.Report{Schema: 1, ID: "abc", Day: "2026-12-16", HA: &ha, Turns: usage.Turns{Satellite: 3}}}}
	srv := usageServer(t, u)
	code, body := asHA(t, srv, "GET", "/v1/ui/usage", "u-admin", true, "")
	for _, want := range []string{`"send":true`, `"last_sent":"2026-12-15T03:17:00Z"`, `"day":"2026-12-16"`, `"satellite":3`} {
		if code != 200 || !strings.Contains(body, want) {
			t.Errorf("view lacks %s: %d %s", want, code, body)
		}
	}
	_, page := call(t, srv, "GET", "/ui", "", "")
	for _, want := range []string{`${usageCard(u)}`, `api("GET", "/v1/ui/usage")`, `T.usage_on`, `T.usage_what`, `T.usage_last`,
		`JSON.stringify(u.report || {}, null, 2)`, `api("PUT", "/v1/ui/usage", { send })`} {
		if !strings.Contains(page, want) {
			t.Errorf("the tab Diagnose has no %s", want)
		}
	}
	// Every language has the texts.
	for _, key := range []string{"usage_title", "usage_ask", "usage_yes", "usage_no", "usage_on", "usage_hint", "usage_what", "usage_last", "usage_never", "usage_now"} {
		if n := strings.Count(page, `"`+key+`":`); n != 3 {
			t.Errorf("%s is in %d languages, want 3", key, n)
		}
	}
}
