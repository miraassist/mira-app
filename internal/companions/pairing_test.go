package companions

import (
	"context"
	"encoding/json"
	"errors"
	"io"
	"net/http"
	"net/http/httptest"
	"regexp"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/miraassist/mira-app/internal/access"
	"github.com/miraassist/mira-app/internal/clock"
)

// fakeCompanion answers Mira's ping and her hand-over (POST /v1/paired) under any path prefix, so one server
// stands for several companions (http://host/a, http://host/b).
type fakeCompanion struct {
	srv    *httptest.Server
	paired chan pairedCall // every hand-over that came
	status int             // the hand-over's answer; 204 when 0
	mu     sync.Mutex
	pings  []string // the bearer of each ping
}

type pairedCall struct {
	auth  string
	token string
}

func newFakeCompanion(t *testing.T) *fakeCompanion {
	t.Helper()
	c := &fakeCompanion{paired: make(chan pairedCall, 4)}
	c.srv = httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch {
		case strings.HasSuffix(r.URL.Path, "/v1/ping"):
			c.mu.Lock()
			c.pings = append(c.pings, r.Header.Get("Authorization"))
			c.mu.Unlock()
			w.WriteHeader(http.StatusNoContent)
		case strings.HasSuffix(r.URL.Path, "/v1/paired") && r.Method == http.MethodPost:
			var p Paired
			json.NewDecoder(r.Body).Decode(&p)
			c.paired <- pairedCall{auth: r.Header.Get("Authorization"), token: p.Token}
			if c.status != 0 {
				w.WriteHeader(c.status)
				io.WriteString(w, "not now")
				return
			}
			w.WriteHeader(http.StatusNoContent)
		default:
			http.NotFound(w, r)
		}
	}))
	t.Cleanup(c.srv.Close)
	return c
}

// notes records the notifications in Home Assistant (decision 58).
type notes struct {
	mu        sync.Mutex
	made      []string
	dismissed chan string
}

func (f *fixture) withNotes() *notes {
	n := &notes{dismissed: make(chan string, 8)}
	f.h.Notify = func(_ context.Context, id, title, msg string) error {
		n.mu.Lock()
		defer n.mu.Unlock()
		n.made = append(n.made, id+"|"+title+"|"+msg)
		return nil
	}
	f.h.Dismiss = func(_ context.Context, id string) error {
		n.dismissed <- id
		return nil
	}
	return n
}

func (f *fixture) ask(url string) (int, PairingCode, string) {
	f.t.Helper()
	rec := f.call("POST", "/v1/companions/requests", "", PairingRequest{Name: "pro", Title: "Mira Pro", URL: url, Token: "its-own-token"})
	var code PairingCode
	json.Unmarshal(rec.Body.Bytes(), &code)
	return rec.Code, code, rec.Body.String()
}

func (f *fixture) only() OpenRequest {
	f.t.Helper()
	list := f.h.Requests()
	if len(list) != 1 {
		f.t.Fatalf("open requests %+v", list)
	}
	return list[0]
}

func TestBS34_APairingRequestAnswersACodeAfterMiraReachedTheCompanion(t *testing.T) {
	f := newFixture(t)
	c := newFakeCompanion(t)
	status, code, body := f.ask(c.srv.URL)
	if status != http.StatusAccepted || !regexp.MustCompile(`^[0-9]{4}$`).MatchString(code.Code) || code.Expires.IsZero() {
		t.Fatalf("answer %d %s", status, body)
	}
	if len(c.pings) != 1 || c.pings[0] != "Bearer its-own-token" {
		t.Errorf("pings %v", c.pings)
	}
	// Nothing written before the owner says yes
	all, _ := f.h.Store.Companions(context.Background())
	tokens, _ := f.h.Store.AccessTokens(context.Background())
	if len(all) != 0 || len(tokens) != 0 {
		t.Errorf("kept %+v %+v", all, tokens)
	}
	if r := f.only(); r.Code != code.Code || r.URL != c.srv.URL || r.Title != "Mira Pro" {
		t.Errorf("open %+v", r)
	}
	if strings.Contains(f.logs.String(), "its-own-token") || !strings.Contains(f.logs.String(), "companion pairing requested") {
		t.Errorf("log %s", f.logs)
	}
}

func TestBS35_ARequestMiraCannotReachOrWithAWrongFieldIsRefused(t *testing.T) {
	f := newFixture(t)
	gone := httptest.NewServer(http.NotFoundHandler())
	gone.Close()
	if status, _, body := f.ask(gone.URL); status != http.StatusUnprocessableEntity || !strings.Contains(body, "Mira cannot reach "+gone.URL) {
		t.Errorf("unreachable: %d %s", status, body)
	}
	rec := f.call("POST", "/v1/companions/requests", "", PairingRequest{Name: "Pro!", Title: "", URL: "nowhere", Token: ""})
	var e Errors
	json.NewDecoder(rec.Body).Decode(&e)
	if rec.Code != http.StatusBadRequest || e.Errors["name"] == "" || e.Errors["title"] == "" || e.Errors["url"] == "" || e.Errors["token"] == "" {
		t.Errorf("wrong fields: %d %+v", rec.Code, e)
	}
	if len(f.h.Requests()) != 0 {
		t.Errorf("open %+v", f.h.Requests())
	}
}

func TestBS36_OpenRequestsAreBoundedAndExpire(t *testing.T) {
	f := newFixture(t)
	clk := clock.NewFake(time.Date(2026, 11, 29, 10, 0, 0, 0, time.UTC))
	f.h.Clock = clk
	n := f.withNotes()
	c := newFakeCompanion(t)
	for _, p := range []string{"/a", "/b", "/c", "/d", "/e"} {
		if status, _, body := f.ask(c.srv.URL + p); status != http.StatusAccepted {
			t.Fatalf("%s: %d %s", p, status, body)
		}
	}
	if status, _, body := f.ask(c.srv.URL + "/f"); status != http.StatusTooManyRequests {
		t.Errorf("the sixth: %d %s", status, body)
	}
	// A request with the address of an open one replaces it
	if status, _, _ := f.ask(c.srv.URL + "/a"); status != http.StatusAccepted || len(f.h.Requests()) != 5 {
		t.Errorf("replacing: %d, open %d", status, len(f.h.Requests()))
	}
	// Gone after 15 minutes on Mira's clock, each with its notification
	clk.Advance(15 * time.Minute)
	for range 5 {
		<-n.dismissed
	}
	if len(f.h.Requests()) != 0 {
		t.Errorf("still open %+v", f.h.Requests())
	}
	if !strings.Contains(f.logs.String(), "companion pairing expired") {
		t.Errorf("log %s", f.logs)
	}
}

func TestBS37_AllowingMakesACompanionTokenAndHandsItOver(t *testing.T) {
	f := newFixture(t)
	c := newFakeCompanion(t)
	f.ask(c.srv.URL)
	if err := f.h.Allow(context.Background(), f.only().ID, "admin-user-id"); err != nil {
		t.Fatal(err)
	}
	got := <-c.paired
	if got.auth != "Bearer its-own-token" || !strings.HasPrefix(got.token, "mira_c_") {
		t.Fatalf("hand-over %+v", got)
	}
	tokens, _ := f.h.Store.AccessTokens(context.Background())
	if len(tokens) != 1 || tokens[0].Kind != access.KindCompanion || tokens[0].Hash == got.token || strings.Contains(tokens[0].Hash, got.token) {
		t.Fatalf("kept %+v", tokens)
	}
	all, _ := f.h.Store.Companions(context.Background())
	if len(all) != 1 || all[0].Name != "pro" || all[0].URL != c.srv.URL || all[0].TokenID != tokens[0].ID || all[0].Token != "its-own-token" {
		t.Fatalf("registration %+v", all)
	}
	// The token works as the companion's
	rec := f.call("GET", "/v1/whoami", got.token, nil)
	if rec.Code != http.StatusOK || !strings.Contains(rec.Body.String(), `"kind":"companion"`) {
		t.Errorf("whoami %d %s", rec.Code, rec.Body)
	}
	logs := f.logs.String()
	if !strings.Contains(logs, "companion pairing allowed") || !strings.Contains(logs, "by=admin-user-id") || strings.Contains(logs, got.token) {
		t.Errorf("log %s", logs)
	}
	if len(f.h.Requests()) != 0 {
		t.Errorf("still open %+v", f.h.Requests())
	}
}

func TestBS38_AHandOverThatFailsLeavesNothingHalfPaired(t *testing.T) {
	f := newFixture(t)
	c := newFakeCompanion(t)
	c.status = http.StatusInternalServerError
	f.ask(c.srv.URL)
	err := f.h.Allow(context.Background(), f.only().ID, "u")
	var ho *HandOverError
	if !errors.As(err, &ho) || !strings.Contains(err.Error(), "answered 500") {
		t.Fatalf("error %v", err)
	}
	<-c.paired
	tokens, _ := f.h.Store.AccessTokens(context.Background())
	all, _ := f.h.Store.Companions(context.Background())
	if len(tokens) != 0 || len(all) != 0 {
		t.Errorf("kept %+v %+v", tokens, all)
	}
	if r := f.only(); !strings.Contains(r.Error, "answered 500") {
		t.Errorf("open %+v", r)
	}
	// The owner's next click is the retry
	c.status = 0
	if err := f.h.Allow(context.Background(), f.only().ID, "u"); err != nil {
		t.Errorf("again: %v", err)
	}
}

func TestBS39_DecliningDropsTheRequestAndCallsNothing(t *testing.T) {
	f := newFixture(t)
	c := newFakeCompanion(t)
	f.ask(c.srv.URL)
	if err := f.h.Decline(context.Background(), f.only().ID, "u"); err != nil {
		t.Fatal(err)
	}
	if len(f.h.Requests()) != 0 || len(c.paired) != 0 {
		t.Errorf("open %+v, hand-overs %d", f.h.Requests(), len(c.paired))
	}
	if err := f.h.Allow(context.Background(), "nope", "u"); !errors.Is(err, ErrNoRequest) {
		t.Errorf("an unknown request: %v", err)
	}
	if !strings.Contains(f.logs.String(), "companion pairing declined") {
		t.Errorf("log %s", f.logs)
	}
}

func TestBS41_ACompanionTokenCallsOnlyWhatACompanionNeeds(t *testing.T) {
	f := newFixture(t)
	tok := f.paired("pro")
	f.paired("zeta")
	if rec := f.call("GET", "/v1/whoami", tok, nil); rec.Code != http.StatusOK {
		t.Errorf("whoami %d", rec.Code)
	}
	// Passed on (this mux has no state route: not 403 is what counts)
	if rec := f.call("GET", "/v1/status", tok, nil); rec.Code == http.StatusForbidden {
		t.Errorf("status %d", rec.Code)
	}
	if rec := f.call("PUT", "/v1/companions/pro", tok, Registration{Title: "Pro", URL: "http://mira-pro:8792", Token: "s"}); rec.Code != http.StatusOK {
		t.Errorf("its own registration %d %s", rec.Code, rec.Body)
	}
	if rec := f.call("PUT", "/v1/companions/zeta", tok, Registration{Title: "Z", URL: "http://mira-pro:8792", Token: "s"}); rec.Code != http.StatusForbidden {
		t.Errorf("another's %d", rec.Code)
	}
	rec := f.call("POST", "/v1/conversation", tok, nil)
	if rec.Code != http.StatusForbidden || !strings.Contains(rec.Body.String(), "a companion token may only") {
		t.Errorf("anything else %d %s", rec.Code, rec.Body)
	}
	if rec := f.call("POST", "/v1/companions/requests", tok, nil); rec.Code != http.StatusForbidden {
		t.Errorf("a request with its token %d", rec.Code)
	}
	own, _ := f.h.Store.CompanionOfToken(context.Background(), f.tokenID(tok))
	calls, _ := f.h.Store.AccessCalls(context.Background(), own.TokenID, 50, 0)
	refused := false
	for _, c := range calls {
		refused = refused || (c.Path == "/v1/conversation" && c.Status == http.StatusForbidden)
	}
	if !refused {
		t.Errorf("the refused call is not in the partner activity: %+v", calls)
	}
}

func TestBS42_ANameIsTakenOverOnlyByANewPairing(t *testing.T) {
	f := newFixture(t)
	old := f.paired("pro")
	c := newFakeCompanion(t)
	f.ask(c.srv.URL)
	if r := f.only(); !r.Replaces {
		t.Fatalf("the card does not say it replaces: %+v", r)
	}
	if err := f.h.Allow(context.Background(), f.only().ID, "u"); err != nil {
		t.Fatal(err)
	}
	got := <-c.paired
	if rec := f.call("GET", "/v1/whoami", old, nil); rec.Code != http.StatusUnauthorized {
		t.Errorf("the old token still works: %d", rec.Code)
	}
	if rec := f.call("GET", "/v1/whoami", got.token, nil); rec.Code != http.StatusOK {
		t.Errorf("the new one: %d", rec.Code)
	}
	all, _ := f.h.Store.Companions(context.Background())
	tokens, _ := f.h.Store.AccessTokens(context.Background())
	if len(all) != 1 || all[0].URL != c.srv.URL || len(tokens) != 1 {
		t.Errorf("kept %+v %+v", all, tokens)
	}
}

func TestBS43_DisconnectingDeletesTheTokenAndTheRegistrationTogether(t *testing.T) {
	f := newFixture(t)
	tok := f.paired("pro")
	if _, err := f.k.Delete(context.Background(), f.tokenID(tok)); err != nil {
		t.Fatal(err)
	}
	if all, _ := f.h.Store.Companions(context.Background()); len(all) != 0 {
		t.Errorf("registration kept %+v", all)
	}
	rec := f.call("PUT", "/v1/companions/pro", tok, Registration{Title: "Pro", URL: "http://mira-pro:8792", Token: "s"})
	if rec.Code != http.StatusUnauthorized || !strings.Contains(rec.Body.String(), "no longer valid") {
		t.Errorf("its next registration %d %s", rec.Code, rec.Body)
	}
}

func TestBS44_APartnerTokenRegistersNoLonger(t *testing.T) {
	f := newFixture(t)
	rec := f.call("PUT", "/v1/companions/pro", f.partner("Pro"), Registration{Title: "Pro", URL: "http://mira-pro:8792", Token: "s"})
	if rec.Code != http.StatusForbidden || !strings.Contains(rec.Body.String(), "a partner token may only ask who it is and the state") {
		t.Errorf("answer %d %s", rec.Code, rec.Body)
	}
}

func TestBS46_APairingRequestShowsAsANotificationInHomeAssistant(t *testing.T) {
	f := newFixture(t)
	n := f.withNotes()
	c := newFakeCompanion(t)
	f.ask(c.srv.URL)
	r := f.only()
	n.mu.Lock()
	made := strings.Join(n.made, "\n")
	n.mu.Unlock()
	if !strings.Contains(made, "mira_pairing_"+r.ID+"|Mira Pro möchte sich mit Mira verbinden|") || !strings.Contains(made, r.Code) ||
		!strings.Contains(made, "(/mira)") {
		t.Fatalf("made %s", made)
	}
	// Dismissed when allowed
	f.h.Allow(context.Background(), r.ID, "u")
	if id := <-n.dismissed; id != "mira_pairing_"+r.ID {
		t.Errorf("dismissed %s", id)
	}
	// and when declined
	f.ask(c.srv.URL)
	r = f.only()
	f.h.Decline(context.Background(), r.ID, "u")
	if id := <-n.dismissed; id != "mira_pairing_"+r.ID {
		t.Errorf("dismissed %s", id)
	}
	// A notification that cannot be made only leaves a log line; the request stays
	f.h.Notify = func(context.Context, string, string, string) error { return errors.New("home assistant away") }
	if status, _, _ := f.ask(c.srv.URL); status != http.StatusAccepted || len(f.h.Requests()) != 1 {
		t.Errorf("without a notification: %d, open %d", status, len(f.h.Requests()))
	}
	if !strings.Contains(f.logs.String(), "the notification of a pairing request could not be made") {
		t.Errorf("log %s", f.logs)
	}
}

// tokenID is the id of the companion token tok.
func (f *fixture) tokenID(tok string) string {
	f.t.Helper()
	rows, _ := f.h.Store.AccessTokens(context.Background())
	for _, r := range rows {
		if r.Kind == access.KindCompanion && r.Hash == access.HashOf(tok) {
			return r.ID
		}
	}
	f.t.Fatalf("no companion token %s…", tok[:10])
	return ""
}
