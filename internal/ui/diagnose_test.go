package ui

import (
	"strings"
	"testing"
)

// DG-07 The tab Diagnose shows the parts and downloads the file
func TestDG07_TheTabDiagnoseShowsThePartsAndDownloadsTheFile(t *testing.T) {
	srv, _, _ := setup(t)
	// Given an admin opens the tab Diagnose: the view and the file are served
	for path, want := range map[string]string{"/v1/ui/diagnose": `"version":"0.45.0"`, "/v1/ui/diagnostics": `"cleaned":["person names"]`} {
		if code, body := asHA(t, srv, "GET", path, "u-admin", true, ""); code != 200 || !strings.Contains(body, want) {
			t.Errorf("%s: %d %s", path, code, body)
		}
		// A user who is no admin gets neither.
		if code, _ := asHA(t, srv, "GET", path, "u-anna", false, ""); code != 403 {
			t.Errorf("%s for a user who is no admin: %d", path, code)
		}
	}
	// Then the page has the tab under Help, its parts and the download
	_, page := call(t, srv, "GET", "/ui", "", "")
	for _, want := range []string{`{ id: "help", tabs: ["guide", "diagnose"] }`, `api("GET", "/v1/ui/diagnose")`,
		`api("GET", "/v1/ui/diagnostics")`, `T.diag_log`, `T.diag_jobs`, `T.diag_threads`, `T.diag_messages`, `T.diag_assessments`,
		`a.download = ` + "`mira-diagnose-"} {
		if !strings.Contains(page, want) {
			t.Errorf("the page has no %s", want)
		}
	}
	// And the card Help on the start page leads to it, for admins
	_, app := call(t, srv, "GET", "/ui/js/app.js", "", "")
	if !strings.Contains(app, `TABS.includes("diagnose") ? this.link(T.tab_diagnose, () => go("diagnose"))`) {
		t.Error("the card Help has no link to the tab Diagnose")
	}
	if strings.Contains(page, `if (!isAdmin) TABS = ["home", "me", "messages", "plans", "memory", "guide", "diagnose"]`) {
		t.Error("the tab is shown to users who are no admins")
	}
}
