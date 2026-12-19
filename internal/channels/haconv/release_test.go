package haconv

import (
	"context"
	"errors"
	"net/http/httptest"
	"testing"

	"github.com/miraassist/mira-app/internal/clock"
	"github.com/miraassist/mira-app/internal/releasewatch"
	"github.com/miraassist/mira-app/internal/store"
	"github.com/miraassist/mira-app/internal/store/storetest"
)

// statusWith is a server whose status has these release options.
func statusWith(t *testing.T, app bool, latest func() (releasewatch.Release, bool)) map[string]any {
	t.Helper()
	st, err := store.Open(context.Background(), store.Options{Path: storetest.Path(t), Clock: clock.Real().Now})
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { st.Close() })
	srv := httptest.NewServer(New(Options{Token: "secret", Conversation: &fakeConversation{}, Store: st, Version: "0.54.0",
		Checks:    map[string]HealthCheck{"ha": func(context.Context) error { return errors.New("not connected") }},
		RunsAsApp: app, LatestRelease: latest}))
	t.Cleanup(srv.Close)
	code, body := do(t, srv, "GET", "/v1/status", "secret", "")
	if code != 200 {
		t.Fatalf("%d %v", code, body)
	}
	return body
}

// NV-01 (the status's part) The newest release is in the status
func TestNV01_TheNewestReleaseIsInTheStatus(t *testing.T) {
	body := statusWith(t, false, func() (releasewatch.Release, bool) {
		return releasewatch.Release{Version: "0.55.0", Title: "0.55.0: Something new", URL: "https://example.org/r"}, true
	})
	rel, _ := body["latest_release"].(map[string]any)
	if body["latest_version"] != "0.55.0" || rel["title"] != "0.55.0: Something new" || rel["url"] != "https://example.org/r" ||
		body["version"] != "0.54.0" {
		t.Errorf("%v", body)
	}
	if _, ok := body["runs_as_app"]; ok {
		t.Errorf("runs_as_app outside the app: %v", body["runs_as_app"])
	}
	// Before the first answer: neither field.
	body = statusWith(t, false, func() (releasewatch.Release, bool) { return releasewatch.Release{}, false })
	if _, ok := body["latest_version"]; ok {
		t.Errorf("before the first answer: %v", body)
	}
}

// NV-03 (the status's part) The HA app says so and has no newest release
func TestNV03_TheHAAppSaysSo(t *testing.T) {
	body := statusWith(t, true, nil)
	if body["runs_as_app"] != true {
		t.Errorf("%v", body["runs_as_app"])
	}
	if _, ok := body["latest_version"]; ok {
		t.Errorf("latest_version in the app: %v", body)
	}
}
