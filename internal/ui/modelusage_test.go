package ui

import (
	"context"
	"errors"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/miraassist/mira-app/internal/modelusage"
)

func modelUsageServer(t *testing.T, v modelusage.View, err error) *httptest.Server {
	t.Helper()
	srv := httptest.NewServer(New(Options{Token: "secret", ModelUsage: func(context.Context) (modelusage.View, error) { return v, err }}))
	t.Cleanup(srv.Close)
	return srv
}

// TU-08 The page's route gives an admin the four ranges per entry, a
// removed entry as gone; a failing read is an error, not an empty card. The
// tab shows them in every language.
func TestTU08_TheRouteGivesTheRangesPerEntry(t *testing.T) {
	srv := modelUsageServer(t, modelusage.View{Entries: []modelusage.Entry{
		{Name: "main", Model: "m", Today: modelusage.Sums{Calls: 1, Prompt: 1000, Cached: 800, Completion: 50, NoUsage: 1}},
		{Name: "alt", Model: "x", Gone: true, Last30: modelusage.Sums{Calls: 3}}}}, nil)
	code, body := asHA(t, srv, "GET", "/v1/ui/model-usage", "u-admin", true, "")
	for _, want := range []string{`"name":"main"`, `"today":{"calls":1,"prompt":1000,"cached":800,"completion":50,"no_usage":1}`,
		`"yesterday":{`, `"last_7_days":{`, `"last_30_days":{"calls":3,`, `"gone":true`} {
		if code != 200 || !strings.Contains(body, want) {
			t.Errorf("the answer lacks %s: %d %s", want, code, body)
		}
	}
	broken := modelUsageServer(t, modelusage.View{}, errors.New("database is locked"))
	if code, body := asHA(t, broken, "GET", "/v1/ui/model-usage", "u-admin", true, ""); code != 500 || !strings.Contains(body, "database is locked") {
		t.Errorf("a failing read: %d %s", code, body)
	}
	_, app := call(t, srv, "GET", "/ui/js/app.js", "", "")
	_, page := call(t, srv, "GET", "/ui", "", "")
	for _, want := range []string{`api("GET", "/v1/ui/model-usage")`, `${this.usageCard()}`, `T.mu_failed(this.usageError)`, `T.mu_no_usage(s.no_usage)`} {
		if !strings.Contains(app, want) {
			t.Errorf("the tab has no %s", want)
		}
	}
	for _, key := range []string{"mu_title", "mu_calls", "mu_input", "mu_cached", "mu_output", "mu_today", "mu_yesterday", "mu_last_7",
		"mu_last_30", "mu_none", "mu_gone", "mu_no_usage", "mu_failed", "mu_hint", "mu_number"} {
		if n := strings.Count(page, `"`+key+`":`); n != 3 {
			t.Errorf("%s is in %d languages, want 3", key, n)
		}
	}
}

// TU-09 Only an admin reads the model usage.
func TestTU09_OnlyAnAdminReadsTheModelUsage(t *testing.T) {
	srv := modelUsageServer(t, modelusage.View{}, nil)
	if code, _ := asHA(t, srv, "GET", "/v1/ui/model-usage", "u-anna", false, ""); code != 403 {
		t.Errorf("a user who is no admin: %d", code)
	}
}
