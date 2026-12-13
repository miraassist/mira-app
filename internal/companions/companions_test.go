package companions

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"github.com/miraassist/mira-app/internal/access/accesstest"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/miraassist/mira-app/internal/access"
	"github.com/miraassist/mira-app/internal/api"
	"github.com/miraassist/mira-app/internal/clock"
	"github.com/miraassist/mira-app/internal/config"
	"github.com/miraassist/mira-app/internal/llm"
	"github.com/miraassist/mira-app/internal/store"
	"github.com/miraassist/mira-app/internal/store/storetest"
)

const integration = "the-integrations-token"

type fixture struct {
	t         *testing.T
	h         *Handler
	k         *access.Keeper
	srv       http.Handler
	logs      *bytes.Buffer
	restarted chan struct{}
	// signers sign the calls of each paired companion's token.
	signers map[string]companionSigner
}

func newFixture(t *testing.T) *fixture {
	t.Helper()
	ctx := context.Background()
	st, err := store.Open(ctx, store.Options{Path: storetest.Path(t), Clock: clock.Real().Now})
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { st.Close() })
	f := &fixture{t: t, logs: &bytes.Buffer{}, restarted: make(chan struct{}, 1)}
	log := slog.New(slog.NewTextHandler(f.logs, nil))
	f.k, err = access.New(ctx, st, integration, log)
	if err != nil {
		t.Fatal(err)
	}
	f.h = &Handler{Store: st, Log: log, Restart: func() { f.restarted <- struct{}{} }, Client: &http.Client{Transport: pingOK{}},
		Tokens: f.k}
	mux := api.NewMux()
	f.h.Register(mux)
	// The page's routes as internal/ui mounts them (its admin check is the page's own).
	mux.Hidden("GET /ui/companion/{name}/{path...}", "test", http.HandlerFunc(f.h.PassPage))
	mux.Hidden("GET /v1/ui/companion/{name}/{path...}", "test", http.HandlerFunc(f.h.PassData))
	mux.Hidden("GET /v1/ui/companions", "test", http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		list, _ := f.h.List(r.Context())
		writeJSON(w, http.StatusOK, list)
	}))
	// The interface's other routes the tests call, described only: their
	// rights are what counts here.
	for _, r := range []api.Route{{Method: "GET", Path: "/v1/status", Right: api.StatusRead},
		{Method: "GET", Path: "/v1/whoami", Right: api.StatusRead}, {Method: "POST", Path: "/v1/conversation", Right: api.Conversation}} {
		mux.Before(r)
	}
	rr, err := access.NewRouteRights(mux.AllRoutes())
	if err != nil {
		t.Fatal(err)
	}
	f.k.SetRoutes(rr)
	f.srv = f.k.Check(mux)
	return f
}

// pingOK answers Mira's call back at a registration (decision 26) for the made-up companions of these tests
// (mira-pro:8792, a:1, b:2); every other call goes out as it is.
type pingOK struct{}

func (pingOK) RoundTrip(r *http.Request) (*http.Response, error) {
	if r.URL.Path == "/v1/ping" && (r.URL.Host == "mira-pro:8792" || r.URL.Host == "a:1" || r.URL.Host == "b:2") {
		return &http.Response{StatusCode: http.StatusNoContent, Body: http.NoBody, Request: r}, nil
	}
	return http.DefaultTransport.RoundTrip(r)
}

// paired pairs the companion name as the owner's "Erlauben" does (decision 53), without the request and the
// hand-over, and answers its companion token.
func (f *fixture) paired(name string) string {
	f.t.Helper()
	tok, row, err := access.NewCompanion(name)
	if err != nil {
		f.t.Fatal(err)
	}
	kept, replaced, err := f.h.Store.PairCompanion(context.Background(), row,
		store.Companion{Name: name, Title: name, URL: "http://mira-pro:8792", Token: "companion-secret"})
	if err != nil {
		f.t.Fatal(err)
	}
	f.k.Forget(replaced...)
	f.k.Remember(kept)
	// It signs its calls (docs/spec/permissions.md, decision 17).
	sg := accesstest.New(f.h.Store.Now)
	if err := f.k.PinCompanionKey(context.Background(), name, sg.PublicKey()); err != nil {
		f.t.Fatal(err)
	}
	if f.signers == nil {
		f.signers = map[string]companionSigner{}
	}
	f.signers[tok] = companionSigner{sg, name}
	return tok
}

// companionSigner signs a paired companion's calls.
type companionSigner struct {
	s    *accesstest.Signer
	name string
}

// unchanged fails when a refused registration changed the one the pairing kept.
func (f *fixture) unchanged() {
	f.t.Helper()
	all, _ := f.h.Store.Companions(context.Background())
	if len(all) != 1 || all[0].URL != "http://mira-pro:8792" || all[0].Title != "pro" || all[0].SkillsPage != "" || all[0].SpeakerURL != "" {
		f.t.Errorf("a refused registration was kept: %+v", all)
	}
}

// partner makes a partner token, as the page made them before decision 46.
func (f *fixture) partner(name string) string {
	f.t.Helper()
	tok, _, err := f.k.Make(context.Background(), name, access.RolePartner)
	if err != nil {
		f.t.Fatal(err)
	}
	return tok
}

func (f *fixture) call(method, path, bearer string, body any) *httptest.ResponseRecorder {
	var b []byte
	if body != nil {
		b, _ = json.Marshal(body)
	}
	req := httptest.NewRequest(method, path, bytes.NewReader(b))
	if bearer != "" {
		req.Header.Set("Authorization", "Bearer "+bearer)
	}
	if cs, ok := f.signers[bearer]; ok {
		req.Header.Set(access.HeaderCall, cs.s.JWT(method, path, b, map[string]any{"companion": cs.name}))
	}
	rec := httptest.NewRecorder()
	f.srv.ServeHTTP(rec, req)
	return rec
}

func TestBS01_ACompanionRegistersWithItsCompanionToken(t *testing.T) {
	f := newFixture(t)
	tok := f.paired("pro")
	rec := f.call("PUT", "/v1/companions/pro", tok, Registration{Title: "Pro", URL: "http://mira-pro:8792", Token: "companion-secret"})
	if rec.Code != http.StatusOK {
		t.Fatalf("answer %d %s", rec.Code, rec.Body)
	}
	list, err := f.h.List(context.Background())
	if err != nil || len(list) != 1 || list[0] != (Companion{Name: "pro", Title: "Pro"}) {
		t.Errorf("list %+v %v", list, err)
	}
	if !strings.Contains(f.logs.String(), "companion registered") || !strings.Contains(f.logs.String(), "http://mira-pro:8792") ||
		strings.Contains(f.logs.String(), "companion-secret") {
		t.Errorf("log %s", f.logs)
	}
}

func TestBS02_AWrongRegistrationIsRefusedPerField(t *testing.T) {
	f := newFixture(t)
	rec := f.call("PUT", "/v1/companions/Pro!", f.paired("pro"), Registration{Title: "Pro", Token: "x"})
	var e Errors
	json.NewDecoder(rec.Body).Decode(&e)
	if rec.Code != http.StatusBadRequest || e.Errors["name"] == "" || e.Errors["url"] == "" {
		t.Errorf("answer %d %+v", rec.Code, e)
	}
}

func TestBS03_ANameIsItsCompanionTokens(t *testing.T) {
	f := newFixture(t)
	pro, zeta := f.paired("pro"), f.paired("zeta")
	reg := Registration{Title: "Pro", URL: "http://b:2", Token: "x"}
	if rec := f.call("PUT", "/v1/companions/pro", zeta, reg); rec.Code != http.StatusForbidden {
		t.Errorf("another companion's token registered pro: %d %s", rec.Code, rec.Body)
	}
	all, _ := f.h.Store.Companions(context.Background())
	for _, c := range all {
		if c.Name == "pro" && c.URL != "http://mira-pro:8792" {
			t.Errorf("pro was taken over: %+v", c)
		}
	}
	if rec := f.call("PUT", "/v1/companions/pro", pro, reg); rec.Code != http.StatusOK {
		t.Errorf("its own token: %d %s", rec.Code, rec.Body)
	}
	if !strings.Contains(f.logs.String(), "a companion token registers another companion's name; refused") {
		t.Errorf("log %s", f.logs)
	}
}

func TestBS04_ACompanionTokenStillReachesNothingElse(t *testing.T) {
	f := newFixture(t)
	tok := f.paired("pro")
	for _, c := range [][2]string{{"GET", "/v1/ui/companions"}, {"POST", "/v1/conversation"}, {"GET", "/v1/ui/companion/pro/state"}} {
		if rec := f.call(c[0], c[1], tok, nil); rec.Code != http.StatusForbidden {
			t.Errorf("%s %s: %d", c[0], c[1], rec.Code)
		}
	}
}

func TestBS05_TheCompanionsPageAndDataArePassedOn(t *testing.T) {
	f := newFixture(t)
	var gotAuth string
	comp := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch r.URL.Path {
		case "/v1/ping":
			w.WriteHeader(http.StatusNoContent)
		case "/ui/":
			w.Header().Set("Content-Type", "text/html")
			w.Write([]byte("<title>Pro</title>"))
		case "/api/state":
			gotAuth = r.Header.Get("Authorization")
			w.Header().Set("Content-Type", "application/json")
			w.Write([]byte(`{"tier":"pro"}`))
		default:
			http.NotFound(w, r)
		}
	}))
	t.Cleanup(comp.Close)
	f.call("PUT", "/v1/companions/pro", f.paired("pro"), Registration{Title: "Pro", URL: comp.URL, Token: "companion-secret"})
	if rec := f.call("GET", "/ui/companion/pro/", "", nil); rec.Code != 200 || !strings.Contains(rec.Body.String(), "<title>Pro</title>") {
		t.Errorf("page %d %s", rec.Code, rec.Body)
	}
	rec := f.call("GET", "/v1/ui/companion/pro/state", integration, nil)
	if rec.Code != 200 || !strings.Contains(rec.Body.String(), `"tier":"pro"`) {
		t.Errorf("data %d %s", rec.Code, rec.Body)
	}
	if gotAuth != "Bearer companion-secret" {
		t.Errorf("the companion got %q, not its own token", gotAuth)
	}
	if rec := f.call("GET", "/ui/companion/other/", "", nil); rec.Code != http.StatusNotFound {
		t.Errorf("an unknown companion: %d", rec.Code)
	}
}

func TestBS06_AnUnreachableCompanionIsSaid(t *testing.T) {
	f := newFixture(t)
	// Reached when it registers (decision 26), gone when its page is used.
	gone := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) { w.WriteHeader(http.StatusNoContent) }))
	if rec := f.call("PUT", "/v1/companions/pro", f.paired("pro"), Registration{Title: "Pro", URL: gone.URL, Token: "x"}); rec.Code != http.StatusOK {
		t.Fatalf("registration %d %s", rec.Code, rec.Body)
	}
	gone.Close()
	rec := f.call("GET", "/v1/ui/companion/pro/state", integration, nil)
	if rec.Code != http.StatusBadGateway || !strings.Contains(rec.Body.String(), "companion pro cannot be reached") {
		t.Errorf("answer %d %s", rec.Code, rec.Body)
	}
	if !strings.Contains(f.logs.String(), "a companion cannot be reached") {
		t.Errorf("no log line")
	}
}

func TestBS08_AReloadRestartsMira(t *testing.T) {
	f := newFixture(t)
	if rec := f.call("POST", "/v1/skills/reload", "", nil); rec.Code != http.StatusUnauthorized {
		t.Errorf("without a token: %d", rec.Code)
	}
	if rec := f.call("POST", "/v1/skills/reload", f.paired("pro"), nil); rec.Code != http.StatusAccepted {
		t.Fatalf("answer %d %s", rec.Code, rec.Body)
	}
	<-f.restarted
}

// fakeModel answers a completion and keeps what it was asked.
type fakeModel struct {
	reply string
	err   error
	got   []llm.ChatRequest
}

func (m *fakeModel) Chat(_ context.Context, req llm.ChatRequest) (*llm.ChatResponse, error) {
	m.got = append(m.got, req)
	if m.err != nil {
		return nil, m.err
	}
	return &llm.ChatResponse{Choices: []llm.Choice{{Message: llm.Message{Role: "assistant", Content: m.reply}}},
		Usage: llm.Usage{PromptTokens: 42, CompletionTokens: 3}}, nil
}

func (f *fixture) models(main, local *fakeModel) {
	f.h.Models = func() map[string]Model {
		return map[string]Model{
			config.MainModel: {Settings: config.LLM{Privacy: config.PrivacyCloud}, Client: main},
			"lokal":          {Settings: config.LLM{Privacy: config.PrivacyLocal}, Client: local},
		}
	}
}

// BS-09 A companion's prompt runs on the model it names
func TestBS09_ACompanionsPromptRunsOnTheModelItNames(t *testing.T) {
	f := newFixture(t)
	main, local := &fakeModel{reply: "sicher"}, &fakeModel{reply: "safe"}
	f.models(main, local)
	tok := f.paired("pro")
	// When a partner token calls POST /v1/complete with a model, a system prompt and a text
	rec := f.call("POST", "/v1/complete", tok, Completion{Model: "lokal", System: "Prüfe.", Text: "Eine Mail."})
	var out Completed
	_ = json.Unmarshal(rec.Body.Bytes(), &out)
	// Then the answer has the model's text, its name, its privacy and the tokens
	if rec.Code != http.StatusOK || out != (Completed{Text: "safe", Model: "lokal", Privacy: config.PrivacyLocal,
		InputTokens: 42, OutputTokens: 3}) {
		t.Fatalf("%d %s", rec.Code, rec.Body)
	}
	if len(local.got) != 1 || local.got[0].Messages[0].Content != "Prüfe." || local.got[0].Messages[1].Content != "Eine Mail." {
		t.Errorf("the model got %+v", local.got)
	}
	// And without a model the main model answers
	rec = f.call("POST", "/v1/complete", tok, Completion{Text: "Eine Mail."})
	if rec.Code != http.StatusOK || !strings.Contains(rec.Body.String(), `"model":"main"`) || len(main.got) != 1 {
		t.Errorf("%d %s", rec.Code, rec.Body)
	}
	// The integration's token may call it too.
	if rec := f.call("POST", "/v1/complete", integration, Completion{Text: "x"}); rec.Code != http.StatusOK {
		t.Errorf("the integration's token: %d %s", rec.Code, rec.Body)
	}
}

// BS-10 The call needs a token, also from the home network
func TestBS10_TheCallNeedsATokenAlsoFromTheHomeNetwork(t *testing.T) {
	f := newFixture(t)
	main := &fakeModel{reply: "x"}
	f.models(main, &fakeModel{})
	for _, bearer := range []string{"", "a-wrong-token"} {
		rec := f.call("POST", "/v1/complete", bearer, Completion{Text: "x"})
		if rec.Code != http.StatusUnauthorized {
			t.Errorf("bearer %q: %d %s", bearer, rec.Code, rec.Body)
		}
	}
	if len(main.got) != 0 {
		t.Errorf("the model was called %d times", len(main.got))
	}
}

// BS-11 local_only refuses a cloud model
func TestBS11_LocalOnlyRefusesACloudModel(t *testing.T) {
	f := newFixture(t)
	main, local := &fakeModel{reply: "x"}, &fakeModel{reply: "y"}
	f.models(main, local)
	tok := f.paired("pro")
	rec := f.call("POST", "/v1/complete", tok, Completion{Text: "x", LocalOnly: true})
	if rec.Code != http.StatusBadRequest || !strings.Contains(rec.Body.String(), "main is a cloud model") || len(main.got) != 0 {
		t.Errorf("%d %s", rec.Code, rec.Body)
	}
	if rec := f.call("POST", "/v1/complete", tok, Completion{Model: "lokal", Text: "x", LocalOnly: true}); rec.Code != http.StatusOK {
		t.Errorf("a local model: %d %s", rec.Code, rec.Body)
	}
}

// BS-12 What does not fit is refused and never logged
func TestBS12_WhatDoesNotFitIsRefusedAndNeverLogged(t *testing.T) {
	f := newFixture(t)
	main := &fakeModel{err: errors.New("503 overloaded")}
	f.models(main, &fakeModel{})
	tok := f.paired("pro")
	secret := "Geheimer Text der Mail"
	if rec := f.call("POST", "/v1/complete", tok, Completion{Text: strings.Repeat("x", maxComplete+1)}); rec.Code != http.StatusBadRequest {
		t.Errorf("too long: %d", rec.Code)
	}
	if rec := f.call("POST", "/v1/complete", tok, Completion{Model: "weg", Text: secret}); rec.Code != http.StatusBadRequest ||
		!strings.Contains(rec.Body.String(), "there are: lokal, main") {
		t.Errorf("unknown model: %d %s", rec.Code, rec.Body)
	}
	if rec := f.call("POST", "/v1/complete", tok, Completion{Text: secret, System: "System geheim"}); rec.Code != http.StatusBadGateway ||
		!strings.Contains(rec.Body.String(), "503 overloaded") {
		t.Errorf("a failing model: %d %s", rec.Code, rec.Body)
	}
	if strings.Contains(f.logs.String(), secret) || strings.Contains(f.logs.String(), "System geheim") {
		t.Errorf("a text in the log:\n%s", f.logs)
	}
	if !strings.Contains(f.logs.String(), "companion model call failed") {
		t.Errorf("no log line for the failure:\n%s", f.logs)
	}
}

// BS-13, the registration's part: once kept, it wakes the servers under the
// companion's address, without the answer waiting; a refused one does not.
func TestBS13_ARegistrationWakesTheCompanionsServers(t *testing.T) {
	f := newFixture(t)
	woken := make(chan string, 2)
	f.h.Wake = func(_ context.Context, url string) { woken <- url }
	tok := f.paired("pro")
	if rec := f.call("PUT", "/v1/companions/pro", tok, Registration{Title: "Pro", URL: "http://mira-pro:8792/", Token: "s"}); rec.Code != http.StatusOK {
		t.Fatalf("answer %d %s", rec.Code, rec.Body)
	}
	if got := <-woken; got != "http://mira-pro:8792" {
		t.Errorf("woken %q", got)
	}
	if rec := f.call("PUT", "/v1/companions/pro", tok, Registration{Title: "", URL: "http://mira-pro:8792", Token: "s"}); rec.Code != http.StatusBadRequest {
		t.Fatalf("answer %d", rec.Code)
	}
	select {
	case got := <-woken:
		t.Errorf("a refused registration woke %q", got)
	default:
	}
}

func TestBS18_ARegistrationIsKeptOnlyWhenMiraReachesTheCompanion(t *testing.T) {
	f := newFixture(t)
	pinged := make(chan string, 1)
	comp := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/v1/ping" || r.Method != http.MethodGet {
			http.NotFound(w, r)
			return
		}
		pinged <- r.Header.Get("Authorization")
		w.WriteHeader(http.StatusNoContent)
	}))
	t.Cleanup(comp.Close)
	rec := f.call("PUT", "/v1/companions/pro", f.paired("pro"), Registration{Title: "Pro", URL: comp.URL + "/", Token: "companion-secret"})
	if rec.Code != http.StatusOK {
		t.Fatalf("answer %d %s", rec.Code, rec.Body)
	}
	select {
	case auth := <-pinged:
		if auth != "Bearer companion-secret" {
			t.Errorf("the call back carried %q, not the companion's token", auth)
		}
	default:
		t.Fatal("Mira kept the registration without calling the companion back")
	}
	if list, _ := f.h.List(context.Background()); len(list) != 1 {
		t.Errorf("list %+v", list)
	}
}

func TestBS19_ACompanionMiraCannotReachIsRefusedWithHerError(t *testing.T) {
	f := newFixture(t)
	gone := httptest.NewServer(http.NotFoundHandler())
	gone.Close()
	refusing := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) { w.WriteHeader(http.StatusUnauthorized) }))
	t.Cleanup(refusing.Close)
	tok := f.paired("pro")
	for _, c := range []struct{ url, says string }{{gone.URL, "refused"}, {refusing.URL, "answered 401"}} {
		rec := f.call("PUT", "/v1/companions/pro", tok, Registration{Title: "Pro", URL: c.url, Token: "companion-secret"})
		var body map[string]string
		json.NewDecoder(rec.Body).Decode(&body)
		if rec.Code != http.StatusUnprocessableEntity || !strings.HasPrefix(body["error"], "Mira cannot reach "+c.url+": ") ||
			!strings.Contains(body["error"], c.says) {
			t.Errorf("%s: answer %d %v", c.url, rec.Code, body)
		}
	}
	f.unchanged()
	logs := f.logs.String()
	if !strings.Contains(logs, "companion not reached") || !strings.Contains(logs, "name=pro") || !strings.Contains(logs, gone.URL) ||
		strings.Contains(logs, "companion-secret") {
		t.Errorf("log %s", logs)
	}
}

func TestBS22_ARegistrationNamesItsSkillsPage(t *testing.T) {
	f := newFixture(t)
	var asked string
	comp := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch r.URL.Path {
		case "/v1/ping":
			w.WriteHeader(http.StatusNoContent)
		default:
			asked = r.URL.Path
			w.Header().Set("Content-Type", "text/html")
			w.Write([]byte("<title>Pro Skills</title>"))
		}
	}))
	t.Cleanup(comp.Close)
	tok := f.paired("pro")
	rec := f.call("PUT", "/v1/companions/pro", tok, Registration{Title: "Pro", URL: comp.URL, Token: "x", SkillsPage: "skills/"})
	if rec.Code != http.StatusOK {
		t.Fatalf("answer %d %s", rec.Code, rec.Body)
	}
	list, err := f.h.List(context.Background())
	if err != nil || len(list) != 1 || list[0] != (Companion{Name: "pro", Title: "Pro", SkillsPage: "skills/"}) {
		t.Errorf("list %+v %v", list, err)
	}
	if raw, _ := json.Marshal(list[0]); !strings.Contains(string(raw), `"skills_page":"skills/"`) {
		t.Errorf("the page reads %s", raw)
	}
	// The skills page's files pass on as the first page's (decision 7).
	page := f.call("GET", "/ui/companion/pro/skills/", "", nil)
	if page.Code != http.StatusOK || asked != "/ui/skills/" || !strings.Contains(page.Body.String(), "Pro Skills") {
		t.Errorf("skills page %d %q %s", page.Code, asked, page.Body)
	}
	// A registration without one has none: the newest registration wins (decision 6).
	if rec := f.call("PUT", "/v1/companions/pro", tok, Registration{Title: "Pro", URL: comp.URL, Token: "x"}); rec.Code != http.StatusOK {
		t.Fatalf("again %d", rec.Code)
	}
	if list, _ := f.h.List(context.Background()); len(list) != 1 || list[0].SkillsPage != "" {
		t.Errorf("list %+v", list)
	}
	if raw, _ := json.Marshal(Companion{Name: "pro", Title: "Pro"}); strings.Contains(string(raw), "skills_page") {
		t.Errorf("without a skills page: %s", raw)
	}
}

func TestBS23_AWrongSkillsPageIsRefused(t *testing.T) {
	f := newFixture(t)
	tok := f.paired("pro")
	for _, p := range []string{"../admin/", "skills/../../x", "/skills/", "http://elsewhere/skills/", "javascript:alert(1)",
		"//elsewhere/", strings.Repeat("s", 65)} {
		rec := f.call("PUT", "/v1/companions/pro", tok, Registration{Title: "Pro", URL: "http://mira-pro:8792", Token: "x", SkillsPage: p})
		var e Errors
		json.NewDecoder(rec.Body).Decode(&e)
		if rec.Code != http.StatusBadRequest || e.Errors["skills_page"] == "" || len(e.Errors) != 1 {
			t.Errorf("%q: answer %d %+v", p, rec.Code, e)
		}
	}
	f.unchanged()
	for _, p := range []string{"skills/", "skills/index.html", strings.Repeat("s", 64)} {
		if rec := f.call("PUT", "/v1/companions/pro", tok, Registration{Title: "Pro", URL: "http://mira-pro:8792", Token: "x", SkillsPage: p}); rec.Code != http.StatusOK {
			t.Errorf("%q: answer %d %s", p, rec.Code, rec.Body)
		}
	}
}

func TestBS27_TheAnswerToARegistrationHandsMirasHomeAssistant(t *testing.T) {
	f := newFixture(t)
	f.h.HomeAssistant = func() (string, string) { return "http://homeassistant:8123", "ha-admin-token" }
	rec := f.call("PUT", "/v1/companions/pro", f.paired("pro"), Registration{Title: "Pro", URL: "http://mira-pro:8792", Token: "companion-secret"})
	var got map[string]map[string]string
	if err := json.NewDecoder(rec.Body).Decode(&got); err != nil || rec.Code != http.StatusOK ||
		rec.Header().Get("Content-Type") != "application/json" {
		t.Fatalf("answer %d %v %v", rec.Code, got, err)
	}
	if ha := got["home_assistant"]; len(got) != 1 || len(ha) != 2 || ha["url"] != "http://homeassistant:8123" || ha["token"] != "ha-admin-token" {
		t.Errorf("answer %v", got)
	}
	if strings.Contains(f.logs.String(), "ha-admin-token") || !strings.Contains(f.logs.String(), "companion registered") {
		t.Errorf("log %s", f.logs)
	}
	// The interface says so (docs/spec/openapi.md).
	mux := api.NewMux()
	f.h.Register(mux)
	for _, r := range mux.Routes() {
		if r.Method == http.MethodPut && r.Path == "/v1/companions/{name}" {
			if _, ok := r.Response.(Registered); !ok || r.Status != http.StatusOK {
				t.Errorf("route %+v", r)
			}
			return
		}
	}
	t.Error("no route PUT /v1/companions/{name}")
}

func TestBS30_ARegistrationNamesTheCompanionsSpeakerRecognition(t *testing.T) {
	f := newFixture(t)
	tok := f.paired("pro")
	reg := Registration{Title: "Pro", URL: "http://mira-pro:8792", Token: "x",
		SpeakerID: &SpeakerID{URL: "http://mira-pro:8792/speaker-id/", Token: "speaker-secret"}}
	if rec := f.call("PUT", "/v1/companions/pro", tok, reg); rec.Code != http.StatusOK {
		t.Fatalf("answer %d %s", rec.Code, rec.Body)
	}
	list, err := f.h.Store.Companions(context.Background())
	if err != nil || len(list) != 1 || list[0].SpeakerURL != "http://mira-pro:8792/speaker-id" || list[0].SpeakerToken != "speaker-secret" {
		t.Fatalf("kept %+v %v", list, err)
	}
	if log := f.logs.String(); !strings.Contains(log, "speaker_id=http://mira-pro:8792/speaker-id") || strings.Contains(log, "speaker-secret") {
		t.Errorf("log %s", log)
	}
	// A registration without it keeps none: the newest registration wins (decision 43).
	reg.SpeakerID = nil
	if rec := f.call("PUT", "/v1/companions/pro", tok, reg); rec.Code != http.StatusOK {
		t.Fatalf("again %d", rec.Code)
	}
	if list, _ := f.h.Store.Companions(context.Background()); len(list) != 1 || list[0].SpeakerURL != "" || list[0].SpeakerToken != "" {
		t.Errorf("kept %+v", list)
	}
}

func TestBS31_AWrongSpeakerIDIsRefusedPerField(t *testing.T) {
	f := newFixture(t)
	rec := f.call("PUT", "/v1/companions/pro", f.paired("pro"), Registration{Title: "Pro", URL: "http://mira-pro:8792", Token: "x",
		SpeakerID: &SpeakerID{URL: "mira-pro"}})
	var e Errors
	json.NewDecoder(rec.Body).Decode(&e)
	if rec.Code != http.StatusBadRequest || e.Errors["speaker_id.url"] == "" || e.Errors["speaker_id.token"] == "" || len(e.Errors) != 2 {
		t.Errorf("answer %d %+v", rec.Code, e)
	}
	f.unchanged()
}
