package ui

import (
	"strings"
	"testing"
)

// RJ-08 The page shows how (docs/spec/run-job.md, step 3)
func TestRJ08_ThePageShowsHow(t *testing.T) {
	srv, _, _ := setup(t)
	_, app := call(t, srv, "GET", "/ui/js/app.js", "", "")
	_, page := call(t, srv, "GET", "/ui", "", "")
	// Then the job's form and the schedule show the action with the skill's and the job's key to copy
	for _, want := range []string{"action: mira.run_job\ndata:\n  skill: ${skill}\n  job: ${job}</pre>",
		`${f.old ? runFromHA(s.name, f.old) : nothing}`, `${runFromHA(it.skill, it.name)}`} {
		if !strings.Contains(app, want) {
			t.Errorf("the page has no %q", want)
		}
	}
	// And beside the switch the text says that a job that is off still runs when started, in each language
	if strings.Count(app, "T.job_off_runs") != 2 {
		t.Errorf("job_off_runs shown %d times", strings.Count(app, "T.job_off_runs"))
	}
	for _, want := range []string{"aber trotzdem, wenn Home Assistant", "but still runs when Home Assistant", "ma gira comunque quando Home Assistant"} {
		if !strings.Contains(page, want) {
			t.Errorf("the texts lack %q", want)
		}
	}
	if strings.Count(page, `"job_from_ha":`) != 3 {
		t.Errorf("job_from_ha in %d languages", strings.Count(page, `"job_from_ha":`))
	}
}
