package removal

import (
	"context"
	"encoding/json"
	"errors"
	"slices"
	"strings"
	"sync"
	"testing"

	haws "github.com/miraassist/mira-app/internal/ha/ws"
	"github.com/miraassist/mira-app/internal/retry"
)

// fakeHA is Home Assistant as the cleanup sees it: its automations, scripts
// and blueprints, the refusals a test sets, and every call in order.
type fakeHA struct {
	mu          sync.Mutex
	automations map[string]bool
	scripts     map[string]bool
	blueprints  map[string]string // path → domain
	inUse       map[string]bool
	refuse      map[string]error // DELETE id → its refusal
	failOnce    map[string]error // DELETE id → a refusal the first time only
	calls       []string
}

func newFake() *fakeHA {
	return &fakeHA{automations: map[string]bool{}, scripts: map[string]bool{}, blueprints: map[string]string{},
		inUse: map[string]bool{}, refuse: map[string]error{}, failOnce: map[string]error{}}
}

func (h *fakeHA) log(s string) { h.calls = append(h.calls, s) }

func (h *fakeHA) Call(ctx context.Context, cmd map[string]any) (json.RawMessage, error) {
	h.mu.Lock()
	defer h.mu.Unlock()
	typ, _ := cmd["type"].(string)
	switch typ {
	case "mira/automation/list":
		h.log(typ)
		return json.RawMessage(`{"automations":[]}`), nil
	case "blueprint/list":
		h.log(typ + " " + cmd["domain"].(string))
		out := map[string]any{}
		for p, d := range h.blueprints {
			if d == cmd["domain"] {
				out[p] = map[string]any{"metadata": map[string]any{"domain": d}}
			}
		}
		return json.Marshal(out)
	case "blueprint/delete":
		p := cmd["path"].(string)
		h.log("blueprint/delete " + p)
		if h.inUse[p] {
			return nil, &haws.Error{Command: typ, Code: "home_assistant_error", Message: "Blueprint in use"}
		}
		delete(h.blueprints, p)
		return json.RawMessage(`null`), nil
	}
	return nil, &haws.Error{Command: typ, Code: "unknown_command", Message: "not in the fake"}
}

func (h *fakeHA) CallService(ctx context.Context, domain, service string, data map[string]any, target *haws.Target) error {
	h.mu.Lock()
	defer h.mu.Unlock()
	h.log(domain + "." + service)
	return nil
}

func (h *fakeHA) SaveAutomationConfig(ctx context.Context, id string, config map[string]any) error {
	return errors.New("not in the fake")
}

func (h *fakeHA) del(kind, id string, have map[string]bool, missing error) error {
	h.mu.Lock()
	defer h.mu.Unlock()
	h.log("DELETE " + kind + " " + id)
	if err := h.failOnce[id]; err != nil {
		delete(h.failOnce, id)
		return err
	}
	if err := h.refuse[id]; err != nil {
		return err
	}
	if !have[id] {
		return missing
	}
	delete(have, id)
	return nil
}

func (h *fakeHA) DeleteAutomationConfig(ctx context.Context, id string) error {
	return h.del("automation", id, h.automations, haws.ErrNoAutomation)
}

func (h *fakeHA) DeleteScriptConfig(ctx context.Context, id string) error {
	return h.del("script", id, h.scripts, haws.ErrNoScript)
}

// fakeOwn is Mira's note of her automations.
type fakeOwn struct {
	mu  sync.Mutex
	ids map[string]bool
}

func (o *fakeOwn) RecordOwnAutomation(ctx context.Context, id, kind string) error { return nil }
func (o *fakeOwn) IsOwnAutomation(ctx context.Context, id string) (bool, error) {
	o.mu.Lock()
	defer o.mu.Unlock()
	return o.ids[id], nil
}
func (o *fakeOwn) ForgetOwnAutomation(ctx context.Context, id string) error {
	o.mu.Lock()
	defer o.mu.Unlock()
	delete(o.ids, id)
	return nil
}
func (o *fakeOwn) OwnAutomationsTakenOver(ctx context.Context) (bool, error) { return true, nil }
func (o *fakeOwn) TakeOverOwnAutomations(ctx context.Context, ids map[string]string) error {
	return nil
}
func (o *fakeOwn) OwnAutomations(ctx context.Context) ([]string, error) {
	o.mu.Lock()
	defer o.mu.Unlock()
	var out []string
	for id := range o.ids {
		out = append(out, id)
	}
	slices.Sort(out)
	return out, nil
}

var noWait = retry.Policy{Attempts: 3}

func cleaner(h *fakeHA, own *fakeOwn, scripts ...string) *Cleaner {
	return New(Options{HA: h, Own: own, Scripts: func() []string { return scripts }, Policy: &noWait})
}

func TestUN01_CleanupDeletesAutomationsScriptsBlueprints(t *testing.T) {
	h := newFake()
	h.automations["a1"], h.automations["a2"], h.automations["user"] = true, true, true
	h.scripts["mira_skill_s_flug"] = true
	h.blueprints["mira/device_run.yaml"] = "automation"
	h.blueprints["mira_skills/s/b.yaml"] = "script"
	h.blueprints["other/x.yaml"] = "automation"
	own := &fakeOwn{ids: map[string]bool{"a1": true, "a2": true}}

	res := cleaner(h, own, "mira_skill_s_flug").Run(context.Background())

	if res.Automations != 2 || res.Scripts != 1 || res.Blueprints != 2 || len(res.Kept) != 0 || len(res.Failed) != 0 {
		t.Fatalf("result %+v", res)
	}
	if h.automations["a1"] || h.automations["a2"] || !h.automations["user"] || h.scripts["mira_skill_s_flug"] {
		t.Errorf("automations %v, scripts %v", h.automations, h.scripts)
	}
	if len(own.ids) != 0 {
		t.Errorf("notes left: %v", own.ids)
	}
	if _, ok := h.blueprints["other/x.yaml"]; !ok || len(h.blueprints) != 1 {
		t.Errorf("blueprints left: %v", h.blueprints)
	}
	// The reloads come after every delete and before any blueprint.
	last := func(prefix string) int {
		i := -1
		for n, c := range h.calls {
			if strings.HasPrefix(c, prefix) {
				i = n
			}
		}
		return i
	}
	first := slices.IndexFunc(h.calls, func(c string) bool { return strings.HasPrefix(c, "blueprint/delete") })
	ar, sr := slices.Index(h.calls, "automation.reload"), slices.Index(h.calls, "script.reload")
	if ar < 0 || sr < 0 || ar < last("DELETE") || sr < last("DELETE") || first < ar || first < sr {
		t.Errorf("order: %v", h.calls)
	}
}

func TestUN02_AutomationAlreadyGoneCountsAsDeleted(t *testing.T) {
	h := newFake()
	own := &fakeOwn{ids: map[string]bool{"gone": true}}
	res := cleaner(h, own).Run(context.Background())
	if res.Automations != 1 || len(res.Failed) != 0 || len(own.ids) != 0 {
		t.Errorf("result %+v, notes %v", res, own.ids)
	}
	if n := slices.Index(h.calls, "DELETE automation gone"); n < 0 || slices.Index(h.calls[n+1:], "DELETE automation gone") >= 0 {
		t.Errorf("tried again: %v", h.calls)
	}
}

func TestUN03_BlueprintInUseIsKeptAndNamed(t *testing.T) {
	h := newFake()
	h.blueprints["mira/device_run.yaml"] = "automation"
	h.inUse["mira/device_run.yaml"] = true
	res := cleaner(h, &fakeOwn{ids: map[string]bool{}}).Run(context.Background())
	if !slices.Equal(res.Kept, []string{"mira/device_run.yaml"}) || res.Blueprints != 0 || len(res.Failed) != 0 {
		t.Errorf("result %+v", res)
	}
	n := 0
	for _, c := range h.calls {
		if c == "blueprint/delete mira/device_run.yaml" {
			n++
		}
	}
	if n != 1 {
		t.Errorf("tried %d times", n)
	}
}

func TestUN04_RefusedDeleteIsNamedAndTheRestGoesOn(t *testing.T) {
	h := newFake()
	h.automations["a1"], h.automations["a2"] = true, true
	h.refuse["a1"] = &haws.ConfigError{Method: "DELETE", ID: "a1", Status: "400 Bad Request", Answer: `{"message":"Message malformed"}`, Code: 400}
	own := &fakeOwn{ids: map[string]bool{"a1": true, "a2": true}}
	res := cleaner(h, own).Run(context.Background())
	if res.Automations != 1 || h.automations["a2"] || !own.ids["a1"] || own.ids["a2"] {
		t.Errorf("result %+v, automations %v, notes %v", res, h.automations, own.ids)
	}
	if len(res.Failed) != 1 || !strings.Contains(res.Failed[0], "a1") || !strings.Contains(res.Failed[0], "Message malformed") {
		t.Errorf("failed %v", res.Failed)
	}
}

func TestUN05_LostConnectionIsTriedAgain(t *testing.T) {
	h := newFake()
	h.automations["a1"] = true
	h.failOnce["a1"] = &haws.ConfigError{Method: "DELETE", ID: "a1", Status: "502 Bad Gateway", Code: 502}
	own := &fakeOwn{ids: map[string]bool{"a1": true}}
	res := cleaner(h, own).Run(context.Background())
	if res.Automations != 1 || len(res.Failed) != 0 || h.automations["a1"] {
		t.Errorf("result %+v", res)
	}
}

func TestMine(t *testing.T) {
	for p, want := range map[string]bool{"mira/x.yaml": true, "mira_skills/s/b.yaml": true, "miraother/x.yaml": false, "homeassistant/motion_light.yaml": false} {
		if Mine(p) != want {
			t.Errorf("%s: %v", p, !want)
		}
	}
}
