package oauth_test

import (
	"context"
	"fmt"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/miraassist/mira-app/internal/clock"
	"github.com/miraassist/mira-app/internal/config"
	"github.com/miraassist/mira-app/internal/i18n"
	"github.com/miraassist/mira-app/internal/oauth"
	"github.com/miraassist/mira-app/internal/skills"
	"github.com/miraassist/mira-app/internal/startools"
	"github.com/miraassist/mira-app/internal/store"
	"github.com/miraassist/mira-app/internal/store/storetest"
)

// plainSkill is a skill "kurse" without a login whose api section names
// prefix, loaded from a folder as Mira loads it.
func plainSkill(t *testing.T, prefix string) skills.Skill {
	t.Helper()
	dir := filepath.Join(t.TempDir(), "kurse")
	if err := os.MkdirAll(dir, 0o755); err != nil {
		t.Fatal(err)
	}
	md := "---\nname: kurse\ndescription: Kurse\nmetadata:\n  mira:\n    api:\n      - url: " + prefix + "\n---\nKurse.\n"
	star := "def kurs(wert):\n    \"\"\"Der Kurs.\n\n    Args:\n        wert (str): Name\n    \"\"\"\n    return api.get(\"" + prefix + "/q\").json()\n"
	for name, body := range map[string]string{"SKILL.md": md, "tools.star": star} {
		if err := os.WriteFile(filepath.Join(dir, name), []byte(body), 0o600); err != nil {
			t.Fatal(err)
		}
	}
	loaded, problems := skills.Load([]string{filepath.Dir(dir)}, map[string]map[string]any{"kurse": {}})
	if len(problems) > 0 || len(loaded) != 1 {
		t.Fatalf("the skill did not load: %v", problems)
	}
	return loaded[0]
}

func plainManager(t *testing.T, sk skills.Skill, hc *http.Client) *oauth.Manager {
	t.Helper()
	clk := clock.NewFake(time.Date(2026, 11, 23, 10, 0, 0, 0, time.UTC))
	st, err := store.Open(context.Background(), store.Options{Path: storetest.Path(t), Clock: clk.Now})
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { st.Close() })
	m, err := oauth.New(context.Background(), oauth.Options{Store: st, Secrets: config.Secrets{Key: "k"},
		Skills: []skills.Skill{sk}, HTTP: hc, Now: clk.Now, Version: "1.2.3"})
	if err != nil {
		t.Fatal(err)
	}
	return m
}

// BO-01 A skill without a login reaches its web API, and only that
func TestBO01_ASkillWithoutALoginReachesItsWebAPIAndOnlyThat(t *testing.T) {
	var auth []string
	srv := httptest.NewTLSServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		auth = append(auth, r.Header.Get("Authorization"))
		_, _ = w.Write([]byte(`{"ok":true}`))
	}))
	defer srv.Close()
	// Given a skill without an oauth section names an api prefix
	sk := plainSkill(t, srv.URL+"/finance")
	if sk.OAuth != nil || len(sk.API) != 1 || sk.API[0].Methods[0] != "GET" || sk.Starlark == nil {
		t.Fatalf("skill %+v", sk)
	}
	m := plainManager(t, sk, srv.Client())
	if m.Connected("kurse") {
		t.Error("a skill without a login counts as connected")
	}
	if !sk.StarlarkUsable(m) {
		t.Error("the tools of a skill without a login are not usable")
	}
	// Then its Starlark tool reaches an address below the prefix, without a token
	status, body, err := m.Request(context.Background(), "kurse", "GET", srv.URL+"/finance/q?s=SAP", nil)
	if err != nil || status != 200 || string(body) != `{"ok":true}` {
		t.Fatalf("below the prefix: %d %q %v", status, body, err)
	}
	if len(auth) != 1 || auth[0] != "" {
		t.Errorf("Authorization %q", auth)
	}
	// And an address elsewhere is refused before anything is sent
	for _, c := range [][2]string{{"GET", srv.URL + "/other"}, {"POST", srv.URL + "/finance/q"}} {
		if _, _, err := m.Request(context.Background(), "kurse", c[0], c[1], nil); err == nil || !strings.Contains(err.Error(), "not allowed") {
			t.Errorf("%s %s: %v", c[0], c[1], err)
		}
	}
	if len(auth) != 1 {
		t.Errorf("requests sent: %d", len(auth))
	}
}

// BO-02 Every request of a Starlark tool names Mira
func TestBO02_EveryRequestOfAStarlarkToolNamesMira(t *testing.T) {
	var agent string
	srv := httptest.NewTLSServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		agent = r.Header.Get("User-Agent")
	}))
	defer srv.Close()
	m := plainManager(t, plainSkill(t, srv.URL), srv.Client())
	if _, _, err := m.Request(context.Background(), "kurse", "GET", srv.URL+"/q", nil); err != nil {
		t.Fatal(err)
	}
	// Then the request carries the header User-Agent Mira, her version and the project's address
	if agent != "Mira/1.2.3 (https://github.com/miraassist/mira-app)" {
		t.Errorf("User-Agent %q", agent)
	}
}

// SL-21 A tools.star without an api section loads and reaches no address
func TestSL21_AToolsStarWithoutAnAPISectionLoadsAndReachesNoAddress(t *testing.T) {
	// Given a skill with a tools.star and no api section
	dir := filepath.Join(t.TempDir(), "rechnen")
	if err := os.MkdirAll(dir, 0o755); err != nil {
		t.Fatal(err)
	}
	md := "---\nname: rechnen\ndescription: Rechnet\n---\nRechnet.\n"
	star := "def doppelt(x):\n    \"\"\"Verdoppelt.\n\n    Args:\n        x (int): Zahl\n    \"\"\"\n    return {\"x\": x * 2}\n\n" +
		"def holen():\n    \"\"\"Holt.\"\"\"\n    return api.get(\"https://example.com/x\").json\n"
	for name, body := range map[string]string{"SKILL.md": md, "tools.star": star} {
		if err := os.WriteFile(filepath.Join(dir, name), []byte(body), 0o600); err != nil {
			t.Fatal(err)
		}
	}
	loaded, problems := skills.Load([]string{filepath.Dir(dir)}, map[string]map[string]any{"rechnen": {}})
	// Then the skill loads with its tools
	if len(problems) > 0 || len(loaded) != 1 || loaded[0].Starlark == nil {
		t.Fatalf("the skill did not load: %v", problems)
	}
	sk := loaded[0]
	m := plainManager(t, sk, http.DefaultClient)
	for _, tl := range skills.StarlarkTools(loaded, m, nil, nil) {
		if tl.WebContent {
			t.Errorf("%s counts as third-party text", tl.Name)
		}
	}
	if !sk.StarlarkUsable(m) {
		t.Error("its tools are not usable")
	}
	res := sk.Starlark.Call(context.Background(), "doppelt", []byte(`{"x":21}`), startools.Env{Requester: m})
	if res.Err != nil || res.Text != `{"x": 42}` && res.Text != `{"x":42}` {
		t.Errorf("doppelt: %q %v", res.Text, res.Err)
	}
	// And api.get from one of them fails naming that the skill has no api section
	res = sk.Starlark.Call(context.Background(), "holen", []byte(`{}`), startools.Env{Requester: m})
	if res.Err == nil || !strings.Contains(res.Err.Error(), "rechnen has no api section") {
		t.Errorf("holen: %v", res.Err)
	}
}

// keySkill is a skill "lager" without a login whose api prefix comes from
// its settings url and token (docs/spec/api-tools.md, decisions 20 and 21),
// loaded as Mira loads it.
func keySkill(t *testing.T, vals map[string]any) (skills.Skill, []skills.Problem) {
	t.Helper()
	dir := filepath.Join(t.TempDir(), "lager")
	if err := os.MkdirAll(dir, 0o755); err != nil {
		t.Fatal(err)
	}
	md := "---\nname: lager\ndescription: Lager\nmetadata:\n  mira:\n    settings:\n      url:\n        description: Adresse\n" +
		"      token:\n        description: Schlüssel\n        secret: true\n    api:\n" +
		"      - url: \"{{ url }}/api/v1/\"\n        token: \"{{ token }}\"\n      - url: \"{{ url }}/offen/\"\n---\nLager.\n"
	star := "def holen(pfad):\n    \"\"\"Holt.\n\n    Args:\n        pfad (str): Pfad\n    \"\"\"\n" +
		"    r = api.get(settings[\"url\"] + pfad)\n    return {\"status\": r.status, \"settings\": sorted(settings.keys())}\n"
	for name, body := range map[string]string{"SKILL.md": md, "tools.star": star} {
		if err := os.WriteFile(filepath.Join(dir, name), []byte(body), 0o600); err != nil {
			t.Fatal(err)
		}
	}
	loaded, problems := skills.Load([]string{filepath.Dir(dir)}, map[string]map[string]any{"lager": vals})
	if len(loaded) != 1 {
		return skills.Skill{}, problems
	}
	return loaded[0], problems
}

// SL-23 A skill without a login sends the key from its settings
func TestSL23_ASkillWithoutALoginSendsTheKeyFromItsSettings(t *testing.T) {
	var auth []string
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		auth = append(auth, r.Header.Get("Authorization"))
		_, _ = w.Write([]byte(`{}`))
	}))
	defer srv.Close()
	// Given a skill without a login whose api prefix is "{{ url }}/api/v1/" with token "{{ token }}"
	// And its settings url and the secret token "abc"
	sk, problems := keySkill(t, map[string]any{"url": srv.URL, "token": "abc"})
	if len(problems) > 0 || len(sk.API) != 2 || sk.API[0].URL != srv.URL+"/api/v1/" || sk.API[0].Token != "abc" {
		t.Fatalf("skill %+v %v", sk.API, problems)
	}
	m := plainManager(t, sk, srv.Client())
	// When its tool calls api.get below the prefix
	res := sk.Starlark.Call(context.Background(), "holen", []byte(`{"pfad":"/api/v1/entities"}`), startools.Env{Requester: m})
	if res.Err != nil {
		t.Fatal(res.Err)
	}
	// Then the request carries "Authorization: Bearer abc"
	if len(auth) != 1 || auth[0] != "Bearer abc" {
		t.Errorf("Authorization %q", auth)
	}
	// And settings in the tool has url but not token
	if !strings.Contains(res.Text, `"url"`) || strings.Contains(res.Text, "token") {
		t.Errorf("settings %s", res.Text)
	}
	// And the log line of the request does not show the token
	for _, e := range res.Events {
		if strings.Contains(fmt.Sprint(e), "abc") {
			t.Errorf("event shows the token: %+v", e)
		}
	}
}

// SL-24 The key goes nowhere else
func TestSL24_TheKeyGoesNowhereElse(t *testing.T) {
	var auth []string
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		auth = append(auth, r.Header.Get("Authorization"))
	}))
	defer srv.Close()
	// Given a skill without a login whose api prefix names a token
	sk, _ := keySkill(t, map[string]any{"url": srv.URL, "token": "abc"})
	m := plainManager(t, sk, srv.Client())
	// When its tool calls an address outside the prefix
	res := sk.Starlark.Call(context.Background(), "holen", []byte(`{"pfad":"/anderswo"}`), startools.Env{Requester: m})
	// Then the call fails before anything is sent
	if res.Err == nil || !strings.Contains(res.Err.Error(), "not allowed") || len(auth) != 0 {
		t.Errorf("outside: %v, %d sent", res.Err, len(auth))
	}
	// And a prefix without a token, or with an empty one, sends no Authorization header
	if res := sk.Starlark.Call(context.Background(), "holen", []byte(`{"pfad":"/offen/x"}`), startools.Env{Requester: m}); res.Err != nil {
		t.Fatal(res.Err)
	}
	empty, _ := keySkill(t, map[string]any{"url": srv.URL, "token": ""})
	me := plainManager(t, empty, srv.Client())
	if res := empty.Starlark.Call(context.Background(), "holen", []byte(`{"pfad":"/api/v1/x"}`), startools.Env{Requester: me}); res.Err != nil {
		t.Fatal(res.Err)
	}
	if len(auth) != 2 || auth[0] != "" || auth[1] != "" {
		t.Errorf("Authorization %q", auth)
	}
}

// SL-25 An http address is a web address like https
func TestSL25_AnHTTPAddressIsAWebAddressLikeHTTPS(t *testing.T) {
	// Given a skill whose api prefix is an http address
	// Then the skill loads and its tool reaches the address (SL-23 runs over http)
	if sk, problems := keySkill(t, map[string]any{"url": "http://lager.example:7745", "token": "abc"}); len(problems) > 0 ||
		sk.API[0].URL != "http://lager.example:7745/api/v1/" {
		t.Errorf("http: %+v %v", sk.API, problems)
	}
	// And a prefix that is empty because its setting is missing, or not a web address, is a problem of the skill naming it
	for _, u := range []string{"", "ftp://lager.example"} {
		_, problems := keySkill(t, map[string]any{"url": u, "token": "abc"})
		if len(problems) != 1 || !strings.Contains(problems[0].Text(i18n.DE), u+"/api/v1/") {
			t.Errorf("%q: %v", u, problems)
		}
	}
}
