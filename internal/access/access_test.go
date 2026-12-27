package access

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

	"github.com/miraassist/mira-app/internal/api"
	"github.com/miraassist/mira-app/internal/clock"
	"github.com/miraassist/mira-app/internal/store"
	"github.com/miraassist/mira-app/internal/store/storetest"
)

const integrationToken = "the-integrations-token"

// seen is what the handler behind the check got.
type seen struct {
	auth, partnerUser, haUser, haAdmin string
	caller                             Caller
	called                             bool
}

// testRouteRights are the service's routes and their rights as the
// registrations set them (the package routes cannot be imported here; PM-01
// checks the service's own).
var testRouteRights = map[string]api.Right{
	"GET /v1/status":                               api.StatusRead,
	"GET /v1/health":                               api.StatusRead,
	"GET /v1/whoami":                               api.StatusRead,
	"POST /v1/conversation":                        api.Conversation,
	"POST /v1/conversation/reset":                  api.Conversation,
	"POST /v1/messages":                            api.MessagesSend,
	"PUT /v1/quiet_mode":                           api.QuietModeSet,
	"POST /v1/assess":                              api.TasksJudge,
	"POST /v1/decide":                              api.TasksJudge,
	"POST /v1/check":                               api.TasksJudge,
	"POST /v1/agent":                               api.AgentsRun,
	"POST /v1/agent/result":                        api.AgentsRun,
	"POST /v1/agent/cancel":                        api.AgentsRun,
	"POST /v1/agent/skill":                         api.AgentsRun,
	"POST /v1/evaluate":                            api.ModelsEvaluate,
	"POST /v1/generate":                            api.ModelsGenerate,
	"POST /v1/complete":                            api.ModelsComplete,
	"POST /v1/mail":                                api.MailDeliver,
	"POST /v1/inbox/paperless":                     api.InboxDeliver,
	"GET /v1/ha/states/{entity_id}":                api.HARead,
	"POST /v1/ha/services/{domain}/{service}":      api.HAAct,
	"GET /v1/oauth/{skill}":                        api.SkillsConnect,
	"PUT /v1/oauth/{skill}/token":                  api.SkillsConnect,
	"POST /v1/skills/reload":                       api.SkillsReload,
	"PUT /v1/companions/{name}":                    api.CompanionRegister,
	"DELETE /v1/companions/{name}":                 api.CompanionRegister,
	"POST /v1/setup":                               api.ServiceSetup,
	"POST /v1/setup/probe":                         api.ServiceSetup,
	"POST /v1/setup/models":                        api.ServiceSetup,
	"GET /v1/setup/providers":                      api.ServiceSetup,
	"POST /v1/unpair":                              api.ServiceSetup,
	"POST /v1/cleanup":                             api.ServiceSetup,
	"GET /v1/backup":                               api.ServiceBackup,
	"POST /v1/restore":                             api.ServiceBackup,
	"GET /v1/diagnostics":                          api.DiagnosticsRead,
	"POST /v1/eval/reset":                          api.EvalReset,
	"GET /v1/ui/agents":                            api.PageView,
	"GET /v1/ui/agents/{id}":                       api.PageView,
	"GET /v1/ui/catalog":                           api.PageView,
	"GET /v1/ui/characters/start":                  api.PageView,
	"GET /v1/ui/characters/telegram_bots":          api.PageView,
	"GET /v1/ui/config":                            api.PageView,
	"GET /v1/ui/connections":                       api.PageView,
	"GET /v1/ui/diagnose":                          api.PageView,
	"GET /v1/ui/diagnostics":                       api.PageView,
	"GET /v1/ui/model-usage":                       api.PageView,
	"GET /v1/ui/edit":                              api.PageView,
	"GET /v1/ui/entities":                          api.PageView,
	"GET /v1/ui/ha":                                api.PageView,
	"GET /v1/ui/schedules":                         api.PageView,
	"GET /v1/ui/tasks":                             api.PageView,
	"GET /v1/ui/tasks/{id}/log":                    api.PageView,
	"GET /v1/ui/urgent_calls":                      api.PageView,
	"GET /v1/ui/companions":                        api.PageView,
	"GET /v1/ui/me":                                api.MeRead,
	"GET /v1/ui/memory":                            api.MemoryOwn,
	"PUT /v1/ui/memory/{id}":                       api.MemoryOwn,
	"DELETE /v1/ui/memory/{id}":                    api.MemoryOwn,
	"GET /v1/ui/memory/export":                     api.MemoryOwn,
	"POST /v1/ui/memory/import":                    api.MemoryOwn,
	"POST /v1/ui/memory/compact":                   api.MemoryCompact,
	"GET /v1/ui/talking-points":                    api.MemoryAll,
	"DELETE /v1/ui/talking-points/{id}":            api.MemoryAll,
	"GET /v1/ui/learning-log":                      api.MemoryAll,
	"GET /v1/ui/plans":                             api.PlansOwn,
	"DELETE /v1/ui/plans/{id}":                     api.PlansOwn,
	"GET /v1/ui/messages":                          api.MessagesOwn,
	"POST /v1/ui/messages/{id}/ack":                api.MessagesAck,
	"GET /v1/ui/voice":                             api.VoiceAll,
	"GET /v1/ui/voice/{person}":                    api.VoiceOwn,
	"DELETE /v1/ui/voice/{person}":                 api.VoiceOwn,
	"POST /v1/ui/voice/{person}/enroll":            api.VoiceOwn,
	"DELETE /v1/ui/voice/{person}/enroll":          api.VoiceOwn,
	"POST /v1/ui/voice/{person}/assign":            api.VoiceOwn,
	"GET /v1/ui/voice/{person}/heard":              api.VoiceOwn,
	"DELETE /v1/ui/tasks/{id}":                     api.TasksManage,
	"POST /v1/ui/tasks/{id}/activate":              api.TasksManage,
	"POST /v1/ui/tasks/{id}/pause":                 api.TasksManage,
	"POST /v1/ui/tasks/{id}/try":                   api.TasksManage,
	"POST /v1/ui/skills/{skill}/tools/{tool}/try":  api.SkillsTry,
	"POST /v1/ui/skills/{skill}/setup/{tool}":      api.SkillsTry,
	"POST /v1/ui/schedules/{skill}/{name}/run":     api.SkillsTry,
	"POST /v1/ui/edit/skills/{name}/mcp-check":     api.SkillsTry,
	"POST /v1/ui/edit/model-check":                 api.SkillsTry,
	"POST /v1/ui/edit/model-list":                  api.SkillsTry,
	"POST /v1/ui/models/{name}/check":              api.SkillsTry,
	"PUT /v1/ui/config":                            api.ConfigEdit,
	"PUT /v1/ui/edit/agents/{name}":                api.ConfigEdit,
	"DELETE /v1/ui/edit/agents/{name}":             api.ConfigEdit,
	"PUT /v1/ui/edit/models/{name}":                api.ConfigEdit,
	"DELETE /v1/ui/edit/models/{name}":             api.ConfigEdit,
	"PUT /v1/ui/edit/skills/{name}":                api.ConfigEdit,
	"PUT /v1/ui/edit/getting-to-know":              api.ConfigEdit,
	"PUT /v1/ui/schedules/{skill}/{name}":          api.ConfigEdit,
	"PUT /v1/ui/skills/{skill}/jobs/{name}":        api.ConfigEdit,
	"DELETE /v1/ui/skills/{skill}/jobs/{name}":     api.ConfigEdit,
	"PUT /v1/ui/remote_address":                    api.ConfigEdit,
	"PUT /v1/ui/ha":                                api.HAConfig,
	"DELETE /v1/ui/ha":                             api.HAConfig,
	"POST /v1/ui/restart":                          api.ConfigEdit,
	"PUT /v1/ui/connections/{skill}":               api.ConfigEdit,
	"DELETE /v1/ui/connections/{skill}/token":      api.ConfigEdit,
	"GET /v1/ui/tokens":                            api.AccessManage,
	"POST /v1/ui/tokens":                           api.AccessManage,
	"DELETE /v1/ui/tokens/{id}":                    api.AccessManage,
	"GET /v1/ui/tokens/{id}/activity":              api.AccessManage,
	"GET /v1/ui/companions/requests":               api.AccessManage,
	"POST /v1/ui/companions/requests/{id}/allow":   api.AccessManage,
	"POST /v1/ui/companions/requests/{id}/decline": api.AccessManage,
	"GET /v1/ui/companion/{name}/{path...}":        api.AccessManage,
	"PUT /v1/ui/companion/{name}/{path...}":        api.AccessManage,
	"POST /v1/ui/companion/{name}/{path...}":       api.AccessManage,
	"DELETE /v1/ui/companion/{name}/{path...}":     api.AccessManage,
}

// testRoutes are every route of the rights' table, and the open ones of
// the pairing and the description.
func testRoutes(t *testing.T) *RouteRights {
	t.Helper()
	var routes []api.Route
	for p, right := range testRouteRights {
		method, path, _ := strings.Cut(p, " ")
		routes = append(routes, api.Route{Method: method, Path: path, Right: right})
	}
	for _, p := range []string{"POST /v1/pair", "GET /v1/pair", "POST /v1/prove", "GET /v1/openapi.json"} {
		method, path, _ := strings.Cut(p, " ")
		routes = append(routes, api.Route{Method: method, Path: path, Open: true})
	}
	rr, err := NewRouteRights(routes)
	if err != nil {
		t.Fatal(err)
	}
	return rr
}

func newKeeper(t *testing.T) (*Keeper, *store.Store, *bytes.Buffer) {
	t.Helper()
	ctx := context.Background()
	st, err := store.Open(ctx, store.Options{Path: storetest.Path(t), Clock: clock.Real().Now})
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { st.Close() })
	var logs bytes.Buffer
	k, err := New(ctx, st, integrationToken, slog.New(slog.NewTextHandler(&logs, nil)))
	if err != nil {
		t.Fatal(err)
	}
	k.SetRoutes(testRoutes(t))
	return k, st, &logs
}

// serve sends one call through the check to a handler that notes what it got.
func serve(k *Keeper, method, path, bearer string, headers map[string]string) (*httptest.ResponseRecorder, *seen) {
	s := &seen{}
	h := k.Check(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		s.called = true
		s.auth = r.Header.Get("Authorization")
		s.partnerUser = r.Header.Get(HeaderPartnerUser)
		s.haUser = r.Header.Get(headerHAUser)
		s.haAdmin = r.Header.Get(headerHAAdmin)
		s.caller, _ = CallerFrom(r.Context())
		w.WriteHeader(http.StatusOK)
	}))
	req := httptest.NewRequest(method, path, nil)
	if bearer != "" {
		req.Header.Set("Authorization", "Bearer "+bearer)
	}
	for k, v := range headers {
		req.Header.Set(k, v)
	}
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, req)
	return rec, s
}

func TestAT01_APartnerTokenIsMadeAndWorks(t *testing.T) {
	k, _, _ := newKeeper(t)
	token, made, err := k.Make(context.Background(), "Elektro Meier", RolePartner)
	if err != nil {
		t.Fatal(err)
	}
	if len(made.Roles) != 1 || made.Roles[0] != RolePartner || made.Name != "Elektro Meier" || !strings.HasPrefix(token, "mira_t_") {
		t.Fatalf("made %+v", made)
	}
	rec, s := serve(k, http.MethodGet, "/v1/status", token, nil)
	if rec.Code != http.StatusOK || !s.called {
		t.Fatalf("status %d, called %v", rec.Code, s.called)
	}
	// Passed on with the integration's token, as an admin without a user.
	if s.auth != "Bearer "+integrationToken {
		t.Fatalf("passed on with %q", s.auth)
	}
	if !s.caller.Has(RolePartner) || s.caller.Name != "Elektro Meier" {
		t.Fatalf("caller %+v", s.caller)
	}
	// A token not made here is not taken for a partner's: refused at once,
	// never passed on (docs/spec/companions.md: a disconnected companion
	// learns it by its 401).
	if rec, s := serve(k, http.MethodGet, "/v1/status", "mira_p_madeup", nil); rec.Code != http.StatusUnauthorized || s.called {
		t.Fatalf("an unknown token: %d, passed on %v", rec.Code, s.called)
	}
}

func TestAT02_TheTokenIsShownOnlyOnceAndStoredAsAHash(t *testing.T) {
	k, st, _ := newKeeper(t)
	token, _, err := k.Make(context.Background(), "Elektro Meier", RolePartner)
	if err != nil {
		t.Fatal(err)
	}
	if !strings.HasPrefix(token, "mira_t_") || len(token) < 40 {
		t.Fatalf("token %q", token)
	}
	stored, err := st.AccessTokens(context.Background())
	if err != nil || len(stored) != 1 {
		t.Fatalf("stored %v, %v", stored, err)
	}
	if stored[0].Hash != hashOf(token) || stored[0].Prefix != token[:prefixLen] {
		t.Fatalf("stored %+v", stored[0])
	}
	var n int
	if err := st.DB().QueryRow(`SELECT count(*) FROM access_tokens WHERE hash = ? OR prefix = ? OR name = ?`,
		token, token, token).Scan(&n); err != nil || n != 0 {
		t.Fatalf("the token itself is in the database: %d, %v", n, err)
	}
	list, _ := k.List(context.Background())
	b, _ := json.Marshal(list)
	if strings.Contains(string(b), token) {
		t.Fatalf("the list shows the token: %s", b)
	}
}

func TestAT03_WhoamiNamesTheCaller(t *testing.T) {
	k, _, _ := newKeeper(t)
	token, _, _ := k.Make(context.Background(), "Elektro Meier", RolePartner)
	for _, tc := range []struct{ bearer, name, kind string }{
		{token, "Elektro Meier", RolePartner},
		{integrationToken, RoleIntegration, RoleIntegration},
	} {
		rec, _ := serve(k, http.MethodGet, "/v1/whoami", tc.bearer, nil)
		var got map[string]any
		_ = json.Unmarshal(rec.Body.Bytes(), &got)
		if rec.Code != http.StatusOK || got["name"] != tc.name || got["kind"] != tc.kind {
			t.Fatalf("%s: %d %v", tc.kind, rec.Code, got)
		}
	}
	if rec, _ := serve(k, http.MethodGet, "/v1/whoami", "wrong", nil); rec.Code != http.StatusUnauthorized {
		t.Fatalf("a wrong token: %d", rec.Code)
	}
}

func TestAT04_ADeletedTokenIsRefusedAtOnce(t *testing.T) {
	k, _, _ := newKeeper(t)
	token, made, _ := k.Make(context.Background(), "Elektro Meier", RolePartner)
	if _, s := serve(k, http.MethodGet, "/v1/status", token, nil); s.auth != "Bearer "+integrationToken {
		t.Fatalf("before: passed on with %q", s.auth)
	}
	if _, err := k.Delete(context.Background(), made.ID); err != nil {
		t.Fatal(err)
	}
	// Refused by the check itself, never passed on.
	if rec, s := serve(k, http.MethodGet, "/v1/status", token, nil); rec.Code != http.StatusUnauthorized || s.called {
		t.Fatalf("after: %d, passed on %v", rec.Code, s.called)
	}
	if rec, _ := serve(k, http.MethodGet, "/v1/whoami", token, nil); rec.Code != http.StatusUnauthorized {
		t.Fatalf("whoami after: %d", rec.Code)
	}
	if _, err := k.Delete(context.Background(), made.ID); !errors.Is(err, store.ErrNotFound) {
		t.Fatalf("deleting again: %v", err)
	}
}

func TestAT05_XPartnerUserCountsOnlyWithAPartnerToken(t *testing.T) {
	k, _, _ := newKeeper(t)
	_, s := serve(k, http.MethodGet, "/v1/status", integrationToken, map[string]string{HeaderPartnerUser: "anna"})
	if s.partnerUser != "" {
		t.Fatalf("the handler saw the partner user %q", s.partnerUser)
	}
	token, _, _ := k.Make(context.Background(), "Elektro Meier", RolePartner)
	_, s = serve(k, http.MethodGet, "/v1/status", token, map[string]string{HeaderPartnerUser: "anna",
		headerHAUser: "someone", headerHAAdmin: "0"})
	if s.caller.PartnerUser != "anna" {
		t.Fatalf("caller %+v", s.caller)
	}
	// Without a Home Assistant user (decision 10).
	if s.haUser != "" || s.haAdmin != "" {
		t.Fatalf("Home Assistant's headers passed on: %q %q", s.haUser, s.haAdmin)
	}
}

func TestAT13_ThePartnerTokenIsRefusedAtTheSetupAndTheBackup(t *testing.T) {
	k, _, _ := newKeeper(t)
	token, _, _ := k.Make(context.Background(), "Elektro Meier", RolePartner)
	for _, p := range []string{"/v1/pair", "/v1/unpair", "/v1/prove", "/v1/setup", "/v1/setup/models", "/v1/backup",
		"/v1/restore", "/v1/cleanup"} {
		rec, s := serve(k, http.MethodPost, p, token, nil)
		if rec.Code != http.StatusForbidden || s.called {
			t.Fatalf("%s: %d, called %v", p, rec.Code, s.called)
		}
	}
	if rec, s := serve(k, http.MethodPost, "/v1/pair", integrationToken, nil); rec.Code != http.StatusOK || !s.called {
		t.Fatalf("the integration's token at the setup: %d", rec.Code)
	}
}

func TestAT06_ASecondTokenWithTheSameNameIsRefused(t *testing.T) {
	k, st, _ := newKeeper(t)
	if _, _, err := k.Make(context.Background(), "Elektro Meier", RolePartner); err != nil {
		t.Fatal(err)
	}
	if _, _, err := k.Make(context.Background(), " Elektro Meier ", RolePartner); !errors.Is(err, ErrNameTaken) {
		t.Fatalf("second: %v", err)
	}
	if _, _, err := k.Make(context.Background(), "elektro MEIER", RolePartner); !errors.Is(err, ErrNameTaken) {
		t.Fatalf("in another case: %v", err)
	}
	if _, _, err := k.Make(context.Background(), "  ", RolePartner); !errors.Is(err, ErrNoName) {
		t.Fatalf("no name: %v", err)
	}
	if list, _ := st.AccessTokens(context.Background()); len(list) != 1 {
		t.Fatalf("stored %d", len(list))
	}
}

func TestAT07_APartnerCallIsRecordedWithItsPartnerUser(t *testing.T) {
	k, st, logs := newKeeper(t)
	token, made, _ := k.Make(context.Background(), "Elektro Meier", RolePartner)
	serve(k, http.MethodGet, "/v1/whoami", token, map[string]string{HeaderPartnerUser: "anna"})
	serve(k, http.MethodPost, "/v1/backup", token, map[string]string{HeaderPartnerUser: "anna"})
	serve(k, http.MethodGet, "/v1/status", integrationToken, nil)
	// The state the Partner service asks all the time is not kept (decision 22).
	serve(k, http.MethodGet, "/v1/status", token, map[string]string{HeaderPartnerUser: "anna"})
	calls, err := st.AccessCalls(context.Background(), made.ID, 50, 0)
	if err != nil || len(calls) != 2 {
		t.Fatalf("calls %+v, %v", calls, err)
	}
	got := map[string]store.AccessCall{}
	for _, c := range calls {
		got[c.Path] = c
	}
	if c := got["/v1/whoami"]; c.TokenName != "Elektro Meier" || c.PartnerUser != "anna" || c.Method != http.MethodGet ||
		c.Status != http.StatusOK {
		t.Fatalf("recorded %+v", c)
	}
	if c := got["/v1/backup"]; c.Status != http.StatusForbidden {
		t.Fatalf("a refused call recorded as %+v", c)
	}
	if !strings.Contains(logs.String(), `msg="partner call" roles=partner token="Elektro Meier" partner_user=anna method=GET path=/v1/whoami status=200`) {
		t.Fatalf("log:\n%s", logs)
	}
	if strings.Contains(logs.String(), "path=/v1/status") {
		t.Fatalf("the state was logged:\n%s", logs)
	}
}

func TestAT08_TheCallRunsAlthoughItsRecordFails(t *testing.T) {
	k, st, logs := newKeeper(t)
	token, _, _ := k.Make(context.Background(), "Elektro Meier", RolePartner)
	if _, err := st.DB().Exec(`DROP TABLE access_log`); err != nil {
		t.Fatal(err)
	}
	rec, _ := serve(k, http.MethodGet, "/v1/whoami", token, map[string]string{HeaderPartnerUser: "anna"})
	if rec.Code != http.StatusOK || !strings.Contains(rec.Body.String(), "Elektro Meier") {
		t.Fatalf("status %d: %s", rec.Code, rec.Body)
	}
	if !strings.Contains(logs.String(), "could not record a partner call") ||
		!strings.Contains(logs.String(), "path=/v1/whoami") {
		t.Fatalf("log:\n%s", logs)
	}
}

func TestAT16_APartnerTokenReadsOnlyWhoItIsAndTheState(t *testing.T) {
	k, st, _ := newKeeper(t)
	token, made, _ := k.Make(context.Background(), "Elektro Meier", RolePartner)
	if rec, _ := serve(k, http.MethodGet, "/v1/whoami", token, nil); rec.Code != http.StatusOK {
		t.Fatalf("whoami: %d", rec.Code)
	}
	if rec, s := serve(k, http.MethodGet, "/v1/status", token, nil); rec.Code != http.StatusOK || !s.called {
		t.Fatalf("status: %d, called %v", rec.Code, s.called)
	}
	refused := []struct{ method, path string }{
		{http.MethodPost, "/v1/ha/services/lock/unlock"},
		{http.MethodGet, "/v1/ha/states/lock.front_door"},
		{http.MethodPost, "/v1/conversation"},
		{http.MethodGet, "/v1/oauth/strava"},
		{http.MethodPut, "/v1/oauth/strava/token"},
		{http.MethodGet, "/v1/ui/config"},
		{http.MethodPut, "/v1/ui/connections/strava"},
		{http.MethodPut, "/v1/ui/edit/skills/own"},
		{http.MethodGet, "/v1/ui/memory"},
		{http.MethodPost, "/v1/status"},
		{http.MethodGet, "/v1/status/"},
		{http.MethodGet, "/v1/openapi.json"},
	}
	for _, c := range refused {
		rec, s := serve(k, c.method, c.path, token, nil)
		if rec.Code != http.StatusForbidden || s.called || !strings.Contains(rec.Body.String(), "may not") {
			t.Fatalf("%s %s: %d, called %v, %s", c.method, c.path, rec.Code, s.called, rec.Body)
		}
		// The integration's token still gets through there.
		if rec, s := serve(k, c.method, c.path, integrationToken, nil); rec.Code != http.StatusOK || !s.called {
			t.Fatalf("%s %s with the integration's token: %d", c.method, c.path, rec.Code)
		}
	}
	calls, err := st.AccessCalls(context.Background(), made.ID, 50, 0)
	if err != nil || len(calls) != 1+len(refused) {
		t.Fatalf("partner activity: %d rows, %v", len(calls), err)
	}
	for _, c := range calls {
		if c.Path != "/v1/whoami" && c.Status != http.StatusForbidden {
			t.Fatalf("a refused call recorded as %+v", c)
		}
	}
}

// PM-02 A caller may do what any of its roles allows
func TestPM02_ACallerMayDoWhatAnyOfItsRolesAllows(t *testing.T) {
	// Given a named token with the roles partner and inbox
	k, _, _ := newKeeper(t)
	token, _, err := k.Make(context.Background(), "Paperless und Partner", RolePartner, RoleInbox)
	if err != nil {
		t.Fatal(err)
	}
	// When it calls GET /v1/status and POST /v1/inbox/paperless and POST /v1/messages
	status, _ := serve(k, http.MethodGet, "/v1/status", token, nil)
	inbox, _ := serve(k, http.MethodPost, "/v1/inbox/paperless", token, nil)
	msg, s := serve(k, http.MethodPost, "/v1/messages", token, nil)
	// Then the first two are answered, the third is 403 naming the right messages.send
	if status.Code != http.StatusOK || inbox.Code != http.StatusOK {
		t.Fatalf("status %d, inbox %d", status.Code, inbox.Code)
	}
	if msg.Code != http.StatusForbidden || s.called || !strings.Contains(msg.Body.String(), "messages.send") {
		t.Fatalf("messages %d %s", msg.Code, msg.Body)
	}
	// A role that does not exist is refused when the token is made.
	if _, _, err := k.Make(context.Background(), "Unsinn", "robot"); !errors.Is(err, ErrRole) {
		t.Fatalf("unknown role: %v", err)
	}
}

// PM-03 Named tokens keep their rights
func TestPM03_NamedTokensKeepTheirRights(t *testing.T) {
	// Given a partner token and a companion token made before this step
	k, st, _ := newKeeper(t)
	partner, _, _ := k.Make(context.Background(), "Elektro Meier", RolePartner)
	companion, row, err := NewCompanion("pro")
	if err != nil {
		t.Fatal(err)
	}
	kept, _, err := st.PairCompanion(context.Background(), row, store.Companion{Name: "pro", Title: "Pro", URL: "http://pro", Token: "t"})
	if err != nil {
		t.Fatal(err)
	}
	k.Remember(kept)
	sg := accesstest.New(st.Now)
	if err := k.PinCompanionKey(context.Background(), "pro", sg.PublicKey()); err != nil {
		t.Fatal(err)
	}
	// When they call what they could call before
	for _, c := range []struct {
		bearer, method, path string
		want                 int
	}{
		{partner, http.MethodGet, "/v1/status", http.StatusOK},
		{partner, http.MethodGet, "/v1/whoami", http.StatusOK},
		{companion, http.MethodGet, "/v1/status", http.StatusOK},
		{companion, http.MethodPut, "/v1/companions/pro", http.StatusOK},
		{companion, http.MethodPost, "/v1/skills/reload", http.StatusOK},
		{companion, http.MethodPost, "/v1/complete", http.StatusOK},
		// Then every call is answered as before, and nothing more is allowed
		{partner, http.MethodPost, "/v1/complete", http.StatusForbidden},
		{partner, http.MethodGet, "/v1/ui/memory", http.StatusForbidden},
		{companion, http.MethodPost, "/v1/conversation", http.StatusForbidden},
		{companion, http.MethodPost, "/v1/inbox/paperless", http.StatusForbidden},
	} {
		var headers map[string]string
		if c.bearer == companion {
			headers = map[string]string{HeaderCall: sg.JWT(c.method, c.path, nil, map[string]any{"companion": "pro"})}
		}
		if rec, _ := serve(k, c.method, c.path, c.bearer, headers); rec.Code != c.want {
			t.Errorf("%s %s: %d, want %d (%s)", c.method, c.path, rec.Code, c.want, rec.Body)
		}
	}
}

// PM-05 A companion acts for its own companion only: the check lets its
// call through with its companion named; the handler refuses another's
// name (internal/companions, BS-41).
func TestPM05_ACompanionActsForItsOwnCompanionOnly(t *testing.T) {
	// Given the companion token of pro
	k, st, _ := newKeeper(t)
	companion, row, _ := NewCompanion("pro")
	kept, _, err := st.PairCompanion(context.Background(), row, store.Companion{Name: "pro", Title: "Pro", URL: "http://pro", Token: "t"})
	if err != nil {
		t.Fatal(err)
	}
	k.Remember(kept)
	sg := accesstest.New(st.Now)
	// When it calls PUT /v1/companions/pro, signed (its key pinned on this first use)
	rec, s := serve(k, http.MethodPut, "/v1/companions/pro", companion,
		map[string]string{HeaderCall: sg.JWT(http.MethodPut, "/v1/companions/pro", nil, map[string]any{"companion": "pro"})})
	// Then it is passed on with its companion
	if rec.Code != http.StatusOK || s.caller.Companion != "pro" || !s.caller.Has(RoleCompanion) {
		t.Fatalf("%d, caller %+v", rec.Code, s.caller)
	}
}

// PM-06 Odd rows of the migration
func TestPM06_OddRowsOfTheMigration(t *testing.T) {
	// Given a companion token whose companion has no registration, and a row of an unknown kind
	ctx := context.Background()
	st, err := store.Open(ctx, store.Options{Path: storetest.Path(t), Clock: clock.Real().Now})
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { st.Close() })
	lonely, _ := newTokenForTest(t)
	if _, err := st.AddAccessToken(ctx, "companion:gone", []string{RoleCompanion}, HashOf(lonely), lonely[:10]); err != nil {
		t.Fatal(err)
	}
	odd, _ := newTokenForTest(t)
	if _, err := st.AddAccessToken(ctx, "Seltsam", nil, HashOf(odd), odd[:10]); err != nil {
		t.Fatal(err)
	}
	// When the table of tokens is migrated (and Mira starts with it)
	var logs bytes.Buffer
	k, err := New(ctx, st, integrationToken, slog.New(slog.NewTextHandler(&logs, nil)))
	if err != nil {
		t.Fatal(err)
	}
	k.SetRoutes(testRoutes(t))
	// Then the first keeps the role companion without a link, the second no role; a log line names each
	if !strings.Contains(logs.String(), `a companion token has no registration`) || !strings.Contains(logs.String(), `token=companion:gone`) ||
		!strings.Contains(logs.String(), `an access token has no role`) || !strings.Contains(logs.String(), `token=Seltsam`) {
		t.Fatalf("log:\n%s", logs.String())
	}
	// And neither may call anything that is a companion's own
	for _, tok := range []string{lonely, odd} {
		if rec, s := serve(k, http.MethodPost, "/v1/complete", tok, nil); rec.Code != http.StatusForbidden || s.called {
			t.Errorf("complete: %d", rec.Code)
		}
		if rec, _ := serve(k, http.MethodPut, "/v1/companions/gone", tok, nil); rec.Code == http.StatusOK && tok == odd {
			t.Errorf("an unknown kind registered")
		}
	}
}

func newTokenForTest(t *testing.T) (string, error) {
	t.Helper()
	tok, err := newToken(tokenPrefix)
	if err != nil {
		t.Fatal(err)
	}
	return tok, nil
}

// PM-51 The inbox takes only a token with inbox.deliver (the check's part;
// a call without such a caller is 401 in the inbox: internal/inbox)
func TestPM51_TheInboxTakesOnlyATokenWithInboxDeliver(t *testing.T) {
	// Given an inbox token and a partner token
	k, _, _ := newKeeper(t)
	inbox, _, _ := k.Make(context.Background(), "Paperless", RoleInbox)
	partner, _, _ := k.Make(context.Background(), "Elektro Meier", RolePartner)
	// When each sends POST /v1/inbox/paperless
	in, s := serve(k, http.MethodPost, "/v1/inbox/paperless", inbox, nil)
	pt, _ := serve(k, http.MethodPost, "/v1/inbox/paperless", partner, nil)
	// Then the inbox token's is passed on with its role, the partner token's is 403 naming inbox.deliver
	if in.Code != http.StatusOK || !s.caller.May(api.InboxDeliver) {
		t.Fatalf("inbox %d, caller %+v", in.Code, s.caller)
	}
	if pt.Code != http.StatusForbidden || !strings.Contains(pt.Body.String(), "inbox.deliver") {
		t.Fatalf("partner %d %s", pt.Code, pt.Body)
	}
}

// pairedPro is the companion pro, paired before signed calls: its token,
// no key pinned.
func pairedPro(t *testing.T) (*Keeper, *store.Store, string, *bytes.Buffer) {
	t.Helper()
	k, st, logs := newKeeper(t)
	companion, row, err := NewCompanion("pro")
	if err != nil {
		t.Fatal(err)
	}
	kept, _, err := st.PairCompanion(context.Background(), row, store.Companion{Name: "pro", Title: "Pro", URL: "http://pro", Token: "t"})
	if err != nil {
		t.Fatal(err)
	}
	k.Remember(kept)
	return k, st, companion, logs
}

func signedHeader(sg *accesstest.Signer, method, path, companion string) map[string]string {
	return map[string]string{HeaderCall: sg.JWT(method, path, nil, map[string]any{"companion": companion})}
}

// PM-40 A companion's key comes with its request and is pinned when allowed
// (the pinning; the request and the allowing: internal/companions)
func TestPM40_ACompanionsKeyIsPinnedWhenAllowed(t *testing.T) {
	// Given a pairing request of the companion pro with its public key
	k, st, companion, _ := pairedPro(t)
	sg := accesstest.New(st.Now)
	// When the owner allows it
	if err := k.PinCompanionKey(context.Background(), "pro", sg.PublicKey()); err != nil {
		t.Fatal(err)
	}
	// Then pro's token and key are kept, and pro's signed calls are answered with the role companion
	rec, s := serve(k, http.MethodGet, "/v1/status", companion, signedHeader(sg, http.MethodGet, "/v1/status", "pro"))
	if rec.Code != http.StatusOK || !s.caller.Has(RoleCompanion) || s.caller.For.Companion != "pro" {
		t.Fatalf("%d %s, caller %+v", rec.Code, rec.Body, s.caller)
	}
	if err := k.PinCompanionKey(context.Background(), "pro", "kein-schluessel"); err == nil {
		t.Fatal("a key that does not read was pinned")
	}
}

// PM-41 A companion paired before pins its key on first use
func TestPM41_ACompanionPairedBeforePinsItsKeyOnFirstUse(t *testing.T) {
	// Given the companion pro paired before this step, no key pinned
	k, st, companion, _ := pairedPro(t)
	sg := accesstest.New(st.Now)
	// When its first signed call comes with its token
	if rec, _ := serve(k, http.MethodGet, "/v1/status", companion, signedHeader(sg, http.MethodGet, "/v1/status", "pro")); rec.Code != http.StatusOK {
		t.Fatalf("first signed call: %d %s", rec.Code, rec.Body)
	}
	// Then its key is pinned, and a later call with only its token is 401 "this service expects signed calls"
	rec, s := serve(k, http.MethodGet, "/v1/status", companion, nil)
	if rec.Code != http.StatusUnauthorized || s.called || !strings.Contains(rec.Body.String(), errSignedCallsOnly) {
		t.Fatalf("%d %s", rec.Code, rec.Body)
	}
}

// PM-42 A companion's call signed with another key is refused
func TestPM42_ACompanionsCallSignedWithAnotherKeyIsRefused(t *testing.T) {
	// Given pro's key pinned
	k, st, companion, logs := pairedPro(t)
	sg := accesstest.New(st.Now)
	_ = k.PinCompanionKey(context.Background(), "pro", sg.PublicKey())
	other := accesstest.New(st.Now)
	// When a call with pro's token comes signed by another key
	rec, s := serve(k, http.MethodGet, "/v1/status", companion, signedHeader(other, http.MethodGet, "/v1/status", "pro"))
	// Then it is 401 "another key is pinned for this companion: pair it again", and a log line names pro and the key's id
	if rec.Code != http.StatusUnauthorized || s.called || !strings.Contains(rec.Body.String(), errAnotherKeyComp) {
		t.Fatalf("%d %s", rec.Code, rec.Body)
	}
	if !strings.Contains(logs.String(), "companion=pro") || !strings.Contains(logs.String(), other.KeyID()) {
		t.Fatalf("log:\n%s", logs)
	}
}
