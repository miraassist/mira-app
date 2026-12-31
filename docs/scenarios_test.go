package docs

import (
	"bufio"
	"io/fs"
	"os"
	"path/filepath"
	"regexp"
	"slices"
	"sort"
	"strconv"
	"strings"
	"testing"
)

// builtSteps are, per feature (its scenario prefix), the steps of its
// switch-over that are built: every scenario tagged with one of them must
// have its Go test.
var builtSteps = map[string][]int{
	"AB": {1, 2, 3, 4},                                          // docs/spec/voicemail.md
	"KN": {1, 2, 3, 4, 5, 6, 7, 8},                              // docs/spec/getting-to-know.md, Steps
	"AE": {2, 3},                                                // docs/spec/tasks-editing.md; step 1 is tested in pytest
	"AG": {1, 2, 3, 4, 5, 6, 7, 8, 9, 10, 11, 12, 13, 14, 15},   // docs/spec/agents.md, Switching over in steps
	"AT": {1, 2, 3, 5},                                          // docs/spec/access-tokens.md, Steps; step 4 is the guide
	"BS": {1, 2, 4, 6, 7, 8, 9, 10, 11, 12, 14, 15, 16, 17, 19}, // docs/spec/companions.md, Steps; step 3 on the test HA (step 5); step 13 in pytest
	"BE": {2, 4, 5},                                             // docs/spec/editing.md, Steps; step 1 predates the map; step 3 in Go (BE-22, 23) and pytest (BE-24, 25)
	"AP": {1},                                                   // docs/spec/app.md, Found by Home Assistant; step 2 in pytest (AP-05 to 07)
	"KO": {1},                                                   // docs/spec/cooking.md, Steps; step 3 is the evals
	"TK": {2, 3},                                                // docs/spec/techo5-cooking.md, Steps; step 1 is tested in miraassist/mira-techo5
	"WT": {1, 5},                                                // docs/spec/weather.md, Steps; step 3 is HC-10, steps 4 and 6 the skill and the evals
	"HK": {1, 2, 4, 5, 6, 7},
	"HW": {1, 2, 3},                                                            // docs/spec/hooks.md, Steps
	"KU": {2, 3, 4},                                                            // docs/spec/kurioses.md; step 5 is the eval
	"MO": {1, 2, 3, 4, 5, 7, 8, 9, 10, 11, 12, 13},                             // docs/spec/models.md, Steps; step 6 in Go (MO-50 to 54) and pytest (MO-55)
	"SC": {1, 2, 3, 6},                                                         // docs/spec/speculative-turns.md
	"SH": {1, 2, 3, 7, 8, 9, 10, 11},                                           // docs/spec/schemas.md, Steps
	"SM": {1, 2, 3, 4, 5, 6},                                                   // docs/spec/skill-mcp.md
	"MX": {1, 2, 3},                                                            // docs/spec/mcp-connections.md
	"EN": {1},                                                                  // docs/spec/endings.md
	"AN": {3},                                                                  // docs/spec/angebote.md; step 2 is tested in pytest, step 4 are evals
	"ML": {1, 2, 3, 6, 7},                                                      // docs/spec/mealie-cooking.md; step 4 is in mira-techo5, step 5 is checked by testha compat, step 8 are evals
	"SG": {1, 3, 4, 5},                                                         // docs/spec/subscription-sign-in.md; step 2 are checks outside the repository
	"BO": {1, 2},                                                               // docs/spec/boerse.md
	"HB": {2, 3},                                                               // docs/spec/homebox.md, Steps; step 1 is SL's step 8
	"MF": {1},                                                                  // docs/spec/main-in-file.md; step 2 in Go (MF-10 to 14) and pytest (MF-15)
	"UN": {1},                                                                  // docs/spec/removal.md, Steps; step 2 in pytest (UN-07 to 09), step 3 is HC-11
	"PC": {2, 3, 5, 6},                                                         // docs/spec/private-choices.md; step 1 was the check on the test HA
	"PA": {1},                                                                  // docs/spec/parsing.md; step 4 is tested in pytest
	"SU": {1},                                                                  // docs/spec/setup-recovery.md; step 2 in pytest; step 4 in Go (SU-10) and pytest (SU-11, 12)
	"FT": {1, 2, 3, 4, 5},                                                      // docs/spec/third-party-mark.md, Steps
	"FP": {1, 2},                                                               // docs/spec/fahrplan.md
	"SP": {3, 7},                                                               // docs/spec/speaker-id.md
	"BK": {1},                                                                  // docs/spec/backup.md; steps 2 and 3 are tested in pytest
	"RA": {2, 3, 4},                                                            // docs/spec/radio.md, Steps
	"CK": {1},                                                                  // docs/spec/tests.md, Steps
	"TS": {7},                                                                  // docs/spec/tests.md, rule 7
	"UC": {2, 3},                                                               // docs/spec/urgent-calls.md, Steps; step 4 in Go (UC-10) and pytest (UC-11 to 13); step 5 in Go (UC-14 to 17) and pytest (UC-18, 19)
	"WK": {2, 3, 4, 6, 7},                                                      // docs/spec/alarm.md, Steps; step 1 was the trial on the test HA
	"SR": {2, 4, 5},                                                            // docs/spec/satellites-rooms.md; steps 1 and 3 are tested in pytest
	"ST": {2, 3, 4, 6, 8, 9, 10, 11},                                           // docs/spec/streaming.md; step 5 is tested in Go (ST-09) and pytest (ST-08, ST-10); step 12 in pytest (ST-26) and on the test HA
	"WS": {2, 4},                                                               // docs/spec/warm-slot.md, Steps
	"VL": {1, 2},                                                               // docs/spec/history.md, Steps
	"ZP": {1, 2, 3},                                                            // docs/spec/schedules.md, Steps
	"TU": {1, 2},                                                               // docs/spec/model-usage.md, Steps
	"UR": {1, 2, 3, 5, 6},                                                      // docs/spec/usage-reports.md, Steps; step 4 is the documents
	"PG": {3, 4},                                                               // docs/spec/skill-programs.md; step 1 is tested in rewe-cli (korb's setup tools)
	"RW": {2, 3},                                                               // docs/spec/rewe.md; step 1 is tested in rewe-cli (korb mcp) against korb-fake
	"CO": {2, 4},                                                               // docs/spec/oauth.md; step 3 is tested in pytest
	"CR": {1, 2, 4, 5, 9, 11},                                                  // docs/spec/characters.md, Steps; step 3 in pytest; step 10 in Go (CR-26, 27) and pytest (CR-28); step 12 in pytest
	"HP": {1, 3},                                                               // docs/spec/context.md, 1.2; step 2 is tested in pytest
	"AD": {1},                                                                  // docs/spec/context.md, 1.1 (every asking device is compared)
	"HU": {1, 3},                                                               // docs/spec/context.md, 1.3; step 2 is tested in pytest
	"FD": {3, 4},                                                               // docs/spec/found-devices.md, Steps
	"WA": {3},                                                                  // docs/spec/waiting-indicator.md, Steps
	"IN": {1, 2, 3, 4, 6, 7, 8, 9, 10, 11, 12, 13, 14, 15, 16},                 // docs/spec/inbox.md, Steps; step 5 (the guide, an end-to-end test) has no scenarios; IN-26's integration side in pytest
	"WL": {2, 3, 5, 6},                                                         // docs/spec/wifi-onboarding.md, Steps
	"HC": {1},                                                                  // docs/spec/ha-compat.md
	"FB": {1, 2, 5, 7, 8},                                                      // docs/spec/fallbacks.md; steps 3 and 6 are tested in pytest
	"MQ": {1},                                                                  // docs/spec/music-quiz.md, Steps
	"SX": {2, 3},                                                               // docs/spec/web-search.md, An own SearXNG server, Steps; step 1 was the trial, step 4 the documents
	"RP": {1, 2},                                                               // docs/spec/random-pick.md, Steps
	"PE": {1},                                                                  // docs/spec/plan-end.md, Steps; step 2 is tested in pytest
	"PS": {1, 2, 3},                                                            // docs/spec/schedule-receiver.md, Steps
	"DV": {3, 6, 7, 8},                                                         // docs/spec/device-onboarding.md, Steps
	"TV": {1, 2, 3, 5, 6, 7},                                                   // docs/spec/thread-history.md, Steps
	"RY": {1, 2, 3, 4, 5, 8},                                                   // docs/spec/retry.md, Steps; step 6 in pytest (RY-50, 51) and Go (RY-52)
	"MS": {1, 2, 3, 4, 5, 6, 7, 8, 9, 10},                                      // docs/spec/messages.md
	"KL": {1, 2, 3},                                                            // docs/spec/keep-listening.md, Steps
	"LG": {1, 2, 3, 4, 5, 6, 8, 11},                                            // docs/spec/i18n.md, Steps; step 7 in Go (LG-35 to 37) and pytest (LG-38, 39) in miraassist/mira
	"LB": {1, 2},                                                               // docs/spec/setting-labels.md, Steps
	"RO": {1, 2, 3, 4, 5, 6, 7, 8},                                             // docs/spec/routines.md, Steps; step 9 in pytest (RO-36, RO-37)
	"BB": {1, 2},                                                               // docs/spec/building-blocks.md, Steps
	"CA": {1, 2, 3, 4, 5},                                                      // docs/spec/calendar.md, Steps
	"HD": {},                                                                   // docs/spec/hacs-default.md; steps 1 and 2 in pytest, step 3 in pytest (HD-22) and Go (HD-23, 25, 26), step 5 in pytest (HD-30 to 38), step 6 in Go (HD-40 to 44)
	"KV": {1, 2},                                                               // docs/spec/kv-cleanup.md, Steps
	"CW": {1, 2, 4, 5, 6, 8},                                                   // docs/spec/device-watch.md, Steps; steps 3 and 7 are tested in pytest (CW-11 to CW-15, CW-26 to CW-29)
	"GW": {2, 7},                                                               // docs/spec/group-watch.md, Steps; steps 1 and 3 in pytest (GW-01 to GW-03, GW-08 to GW-16), step 4 in Go (GW-17 to GW-20) and pytest (GW-19, GW-21), step 6 in pytest (GW-22 to GW-26)
	"LD": {1, 2},                                                               // docs/spec/list-walk.md, Steps
	"TD": {2, 4},                                                               // docs/spec/todo-due.md, Steps; step 1 dropped, step 3 is built with the inbox's step 10
	"RM": {1, 2, 3, 4, 8, 9, 10, 11},                                           // docs/spec/remote-agents.md, Steps; step 0 (the fake A2A agent) has no scenarios; step 5 in Go (RM-15, RM-16) and pytest (RM-15 to RM-17)
	"SQ": {1},                                                                  // docs/spec/skill-source.md, Steps
	"SB": {1, 2, 3, 5},                                                         // docs/spec/skill-files.md, Steps; step 4 is the guide
	"HE": {1, 2},                                                               // docs/spec/ha-api.md, Steps
	"OA": {1, 2},                                                               // docs/spec/openapi.md, Steps
	"SV": {1, 4},                                                               // docs/spec/strava.md, Steps; step 2 is the run end to end on the test HA
	"ET": {1},                                                                  // docs/spec/evals.md, Tool calls in the log, Steps
	"RV": {1},                                                                  // docs/spec/evals.md, Rules, Steps
	"GH": {1},                                                                  // docs/spec/evals.md, Requests on GitHub, Steps
	"SL": {1, 2, 3, 4, 7, 8, 9, 10, 11},                                        // docs/spec/api-tools.md, Steps
	"YT": {2},                                                                  // docs/spec/youtube.md, Steps; step 3 is the run end to end on the test HA
	"SJ": {1, 2, 3, 4, 5, 6, 7},                                                // docs/spec/scheduled-jobs.md, Steps
	"DO": {1, 2},                                                               // docs/spec/day-overview.md, Steps
	"MU": {1, 2, 4, 5, 6, 7, 8, 9, 10, 11, 12, 13, 14, 16, 17, 19, 20, 21, 22}, // docs/spec/music-players.md, Steps; step 3 is the run on live
	"NV": {1},                                                                  // docs/spec/service-update.md, Steps
	"BU": {1},                                                                  // docs/spec/bulletins.md, Steps; step 2 is tests/ui (Playwright); of steps 3 and 4, BU-14 and BU-16 are Go, BU-15 the integration's pytest, BU-17 speaker-id's own tests
	"CX": {1, 2, 3, 5},                                                         // docs/spec/context-history.md, Steps; CX-07 is in internal/mcp; step 4: CX-09 is speaker-id's own test (test_match.py), CX-10 Go (internal/speakerid, cmd/mira)
	"IR": {1, 2},                                                               // docs/spec/intent-results.md, Steps
	"FS": {1, 3},                                                               // docs/spec/flight-status.md, Steps; step 2 is the run on the test HA
	"DP": {1, 2, 3, 4},                                                         // docs/spec/pictures.md
	"TC": {2, 3, 5},                                                            // docs/spec/telegram-history.md, Steps; step 1 is tested in pytest (TC-01, TC-02)
	"TG": {2},                                                                  // docs/spec/telegram-streaming.md, Steps; step 3 is tested in pytest in miraassist/mira (TG-04 to TG-10)
	"DL": {1, 2, 3},                                                            // docs/spec/deadlines.md, Steps; step 4 is the run on the test HA, step 5 the guide
	"EP": {1, 2, 3, 4},                                                         // docs/spec/meal-plan.md, Steps
	"RC": {1, 2, 3, 4},                                                         // docs/spec/calculating.md, Steps
	"DG": {1, 2, 5},                                                            // docs/spec/diagnostics.md, Steps; step 3 is tested in pytest in miraassist/mira (DG-08, DG-09)
	"DM": {2, 3},                                                               // docs/spec/decision-models.md, Steps; step 1 was the trial; step 4 in Go (DM-50 to 53), pytest in miraassist/mira (DM-54 to 57) and testha (DM-58)
	"PM": {1, 4, 5, 9, 10},                                                     // docs/spec/permissions.md, Steps; step 2 in Go and pytest in miraassist/mira (PM-33)
	"GT": {1},                                                                  // docs/spec/generation-tasks.md, Steps; step 2 in pytest in miraassist/mira (GT-20 to 23), step 3 the fake, step 4 testha (GT-30)
	"RQ": {1, 4},                                                               // docs/spec/room-quiet.md, Steps; step 2 in pytest in miraassist/mira (RQ-09 to RQ-12), step 3 the guide
	"QA": {1},                                                                  // docs/spec/automation-question.md, Steps; step 2 in Go (QA-10) and pytest in miraassist/mira (QA-10, QA-11), step 3 the guide
	"RE": {1},
	"WN": {1},    // docs/spec/whats-new-speaker.md, Steps; step 2 the guide                                                          // docs/spec/room-receiver.md, Steps; step 2 in Go (RE-11, RE-12) and evals (RE-13, RE-14), step 3 in pytest in miraassist/mira (RE-15, RE-16), step 4 the guide
	"RJ": {1, 3}, // docs/spec/run-job.md, Steps; step 2 in pytest in miraassist/mira (RJ-06, RJ-07)
	"OK": {1, 4}, // docs/spec/personal-calendars.md, Steps; step 2 in pytest in miraassist/mira (OK-10 to OK-12), step 3 the documents; step 4 also in pytest (OK-18)
}

var (
	reTag      = regexp.MustCompile(`^\s*@step(\d+)\b`)
	reScenario = regexp.MustCompile(`^\s*Scenario:\s*([A-Z]+)-([0-9A-Z]+)\b`)
	// A scenario test: Test, the two-letter prefix and the number (07, 100,
	// A1), an underscore.
	reTest = regexp.MustCompile(`^func Test([A-Z]{2}(?:[0-9]+|[A-Z][0-9]+))_\w*\(t \*testing\.T\)`)
)

type scenario struct {
	id   string // "AG07"
	step int
	file string
}

// Every scenario of a built step has a Go test carrying its number, and
// every such test belongs to a scenario that exists.
func TestScenariosHaveTests(t *testing.T) {
	scenarios := readScenarios(t)
	tests := readTests(t)
	for id, sc := range scenarios {
		if slices.Contains(builtSteps[prefixOf(id)], sc.step) {
			if _, ok := tests[id]; !ok {
				t.Errorf("%s (%s, step %d) has no test Test%s_…", id, sc.file, sc.step, id)
			}
		}
	}
	var unknown []string
	for id, file := range tests {
		if _, ok := scenarios[id]; !ok {
			unknown = append(unknown, id+" in "+file)
		}
	}
	sort.Strings(unknown)
	for _, u := range unknown {
		t.Errorf("test Test%s has no scenario", u)
	}
}

// prefixOf is a scenario id's feature prefix: "AG07" → "AG", "AGA1" → "AG".
func prefixOf(id string) string {
	for p := range builtSteps {
		if strings.HasPrefix(id, p) {
			return p
		}
	}
	return ""
}

func readScenarios(t *testing.T) map[string]scenario {
	t.Helper()
	files, err := filepath.Glob("spec/*.feature")
	if err != nil || len(files) == 0 {
		t.Fatalf("no feature files: %v", err)
	}
	out := map[string]scenario{}
	for _, f := range files {
		file, err := os.Open(f)
		if err != nil {
			t.Fatal(err)
		}
		step := 0
		sc := bufio.NewScanner(file)
		for sc.Scan() {
			line := sc.Text()
			if m := reTag.FindStringSubmatch(line); m != nil {
				step, _ = strconv.Atoi(m[1])
				continue
			}
			if m := reScenario.FindStringSubmatch(line); m != nil {
				id := m[1] + m[2]
				if _, dup := out[id]; dup {
					t.Errorf("%s: scenario %s-%s twice", f, m[1], m[2])
				}
				if step == 0 {
					t.Errorf("%s: scenario %s-%s has no @step tag", f, m[1], m[2])
				}
				out[id] = scenario{id: id, step: step, file: f}
				step = 0
			}
		}
		file.Close()
	}
	return out
}

// readTests finds the scenario tests in the whole module: Test<ID>_….
func readTests(t *testing.T) map[string]string {
	t.Helper()
	out := map[string]string{}
	err := filepath.WalkDir("..", func(path string, d fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		if d.IsDir() && (strings.HasPrefix(d.Name(), ".") && d.Name() != ".." || d.Name() == "node_modules") {
			return filepath.SkipDir
		}
		// Of the test environment only the fakes' folders: the rest is the
		// test HA's data.
		if d.IsDir() && filepath.Base(filepath.Dir(path)) == "testenv" && !strings.HasSuffix(d.Name(), "_fake") {
			return filepath.SkipDir
		}
		if d.IsDir() || !strings.HasSuffix(path, "_test.go") {
			return nil
		}
		raw, err := os.ReadFile(path)
		if err != nil {
			return err
		}
		for _, line := range strings.Split(string(raw), "\n") {
			if m := reTest.FindStringSubmatch(line); m != nil && prefixOf(m[1]) != "" {
				out[m[1]] = path
			}
		}
		return nil
	})
	if err != nil {
		t.Fatal(err)
	}
	return out
}
