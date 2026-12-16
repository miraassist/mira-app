package usage

import (
	"context"
	"crypto/ed25519"
	"crypto/sha256"
	"encoding/base64"
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"os"
	"regexp"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/miraassist/mira-app/internal/clock"
	"github.com/miraassist/mira-app/internal/store"
	"github.com/miraassist/mira-app/internal/store/storetest"
	"github.com/miraassist/mira-app/internal/testsupport/logcap"
)

// loc is the house's time zone in these tests: a fixed one, so a day is the
// same at any time the tests run.
var loc = time.FixedZone("house", 3600)

// call is one request Mira Cloud got.
type call struct {
	method, path string
	report       Report
	jwt          string
	body         []byte
}

// answer is how the fake Mira Cloud answers its n-th request (0 first).
type answer func(n int) (status int, header http.Header, body string)

func ok(int) (int, http.Header, string) { return http.StatusNoContent, nil, "" }

type env struct {
	t     *testing.T
	clk   *clock.Fake
	st    *store.Store
	r     *Reporter
	calls chan call
	log   *logcap.Lines
	saved []bool
}

// newEnv is a reporter at now with the owner's answer send, a store and a
// fake Mira Cloud answering as ans says.
func newEnv(t *testing.T, now time.Time, send *bool, ans answer) *env {
	t.Helper()
	logger, lines := logcap.Logger()
	e := &env{t: t, clk: clock.NewFake(now), calls: make(chan call, 32), log: lines}
	st, err := store.Open(context.Background(), store.Options{Path: storetest.Path(t), Clock: e.clk.Now})
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { st.Close() })
	e.st = st
	var mu sync.Mutex
	n := 0
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, req *http.Request) {
		mu.Lock()
		i := n
		n++
		mu.Unlock()
		c := call{method: req.Method, path: req.URL.Path, jwt: req.Header.Get(HeaderUsage)}
		raw, _ := io.ReadAll(req.Body)
		c.body = raw
		if req.Method == http.MethodPost {
			if err := json.Unmarshal(raw, &c.report); err != nil {
				t.Errorf("the report does not read: %v", err)
			}
		}
		status, header, body := ans(i)
		for k, v := range header {
			w.Header()[k] = v
		}
		e.calls <- c
		w.WriteHeader(status)
		_, _ = io.WriteString(w, body)
	}))
	t.Cleanup(srv.Close)
	e.r = New(Options{Store: st, Clock: e.clk, Loc: loc, Log: logger,
		URL: srv.URL + "/v1/usage", Send: send, UserAgent: "Mira/test",
		Save:  func(_ context.Context, on bool) error { e.saved = append(e.saved, on); return nil },
		Facts: func(context.Context) (Facts, error) { return facts(), nil }})
	if err := e.r.Start(context.Background()); err != nil {
		t.Fatal(err)
	}
	return e
}

// run starts the reporter's loop until the test ends.
func (e *env) run() {
	ctx, cancel := context.WithCancel(context.Background())
	done := make(chan struct{})
	go func() { defer close(done); e.r.Run(ctx) }()
	e.t.Cleanup(func() { cancel(); <-done })
}

// waits is the signal that the loop waits on the clock again.
func (e *env) waits() { <-e.clk.AwaitWaiters(1) }

func (e *env) next() call {
	e.t.Helper()
	return <-e.calls
}

func (e *env) days() map[string]map[string]int {
	e.t.Helper()
	d, err := e.st.UsageDays(context.Background())
	if err != nil {
		e.t.Fatal(err)
	}
	return d
}

func (e *env) count(day string, names ...string) {
	e.t.Helper()
	if err := e.st.AddUsage(context.Background(), day, names...); err != nil {
		e.t.Fatal(err)
	}
}

func yes() *bool { b := true; return &b }

func facts() Facts {
	return Facts{Mira: "0.48.0", Integration: "0.42.0", MusicAssistant: "2.7.3", HA: "2026.12.1", Install: "app", OS: "linux/amd64", Language: "de", Country: "DE",
		Models:     []Model{{Name: "main", Privacy: "cloud", Model: "gemini-3-flash"}},
		Skills:     Skills{Shipped: []string{"wecker", "briefing"}, Source: []string{"x"}, Own: 2},
		Satellites: 4, Persons: 2, Characters: 1, Companions: []string{"pro"}}
}

// day is 15 December 2026 at a time of the house.
func day(hour, minute int) time.Time { return time.Date(2026, 12, 15, hour, minute, 0, 0, loc) }

// UR-01 Nothing is counted before the owner agrees
func TestUR01_NothingIsCountedBeforeTheOwnerAgrees(t *testing.T) {
	e := newEnv(t, day(10, 0), nil, ok)
	e.r.Count(context.Background(), Satellite, day(10, 0), time.Second, false)
	if d := e.days(); len(d) != 0 {
		t.Errorf("counted: %v", d)
	}
	if id, _ := e.st.UsageID(context.Background()); id != "" {
		t.Errorf("an id without consent: %q", id)
	}
	if v := e.r.View(context.Background()); v.Asked || v.Send || v.Report == nil || v.Report.ID != "" {
		t.Errorf("view before asking: %+v", v)
	}
}

// UR-03 A failed turn and the durations are counted on the turn's local day
func TestUR03_AFailedTurnAndTheDurationsAreCountedOnTheTurnsLocalDay(t *testing.T) {
	e := newEnv(t, day(23, 59), yes(), ok)
	started := day(23, 59).Add(59 * time.Second)
	e.r.Count(context.Background(), Satellite, started, 3*time.Second, true)
	e.r.Count(context.Background(), Telegram, started, 400*time.Millisecond, false)
	e.r.Count(context.Background(), App, started, 9*time.Second, false)
	d := e.days()
	want := map[string]int{countSatellite: 1, countTelegram: 1, countApp: 1, countFailed: 1, countLT4000: 1, countLT1000: 1, countMore: 1}
	if len(d) != 1 || !equal(d["2026-12-15"], want) {
		t.Errorf("counts %v, want only 2026-12-15 with %v", d, want)
	}
}

func equal(a, b map[string]int) bool {
	if len(a) != len(b) {
		return false
	}
	for k, v := range a {
		if b[k] != v {
			return false
		}
	}
	return true
}

// UR-04 The report holds counts, versions and skills, and no names
func TestUR04_TheReportHoldsCountsVersionsAndSkillsAndNoNames(t *testing.T) {
	counts := map[string]int{countSatellite: 41, countApp: 3, countBrowser: 2, countTelegram: 5, countFailed: 1,
		countLT1000: 4, countLT2000: 18, countLT4000: 22, countLT8000: 6, countMore: 1}
	got, err := json.MarshalIndent(Build("k3q7m2v6x4b5n5c4t6r7w2y3za", "2026-12-15", counts, facts()), "", "  ")
	if err != nil {
		t.Fatal(err)
	}
	want, err := os.ReadFile("testdata/report.json")
	if err != nil {
		t.Fatal(err)
	}
	// The example's id has the form Mira makes (decision 9): Mira Cloud
	// checks it against the same rule.
	if !regexp.MustCompile(`^[a-z2-7]{26}$`).Match(regexp.MustCompile(`"id": "([^"]*)"`).FindSubmatch(want)[1]) {
		t.Error("the example's id is no usage id")
	}
	var g, w any
	_ = json.Unmarshal(got, &g)
	if err := json.Unmarshal(want, &w); err != nil {
		t.Fatal(err)
	}
	gj, _ := json.Marshal(g)
	wj, _ := json.Marshal(w)
	if string(gj) != string(wj) {
		t.Errorf("report\n%s\nwant (testdata/report.json, the spec's example)\n%s", got, want)
	}
	// The own skills are counted, not named; no field holds a name or a
	// time of a turn: the report's keys are the spec's and no more.
	keys := regexp.MustCompile(`"([a-z_0-9]+)":`).FindAllStringSubmatch(string(got), -1)
	allowed := map[string]bool{}
	for _, k := range strings.Fields("schema id day mira integration ha music_assistant install os language country turns satellite app browser telegram failed ms lt1000 lt2000 lt4000 lt8000 more models name privacy model skills shipped source own satellites persons characters companions") {
		allowed[k] = true
	}
	for _, k := range keys {
		if !allowed[k[1]] {
			t.Errorf("the report has a field the spec does not name: %s", k[1])
		}
	}
	// Home Assistant's version not read: null, not a made-up one.
	f := facts()
	f.HA = ""
	if r := Build("x", "2026-12-15", nil, f); r.HA != nil {
		t.Errorf("ha without a version: %v", *r.HA)
	}
}

// UR-05 Agreeing makes a usage id, withdrawing deletes it
func TestUR05_AgreeingMakesAUsageIDWithdrawingDeletesIt(t *testing.T) {
	ctx := context.Background()
	e := newEnv(t, day(10, 0), nil, ok)
	if err := e.r.Set(ctx, true); err != nil {
		t.Fatal(err)
	}
	first, _ := e.st.UsageID(ctx)
	if !regexp.MustCompile(`^[a-z2-7]{26}$`).MatchString(first) {
		t.Fatalf("usage id %q", first)
	}
	if err := e.r.Set(ctx, false); err != nil {
		t.Fatal(err)
	}
	if id, _ := e.st.UsageID(ctx); id != "" {
		t.Errorf("id after withdrawing: %q", id)
	}
	if err := e.r.Set(ctx, true); err != nil {
		t.Fatal(err)
	}
	second, _ := e.st.UsageID(ctx)
	if second == "" || second == first {
		t.Errorf("agreeing again: %q after %q", second, first)
	}
	if len(e.saved) != 3 || !e.saved[0] || e.saved[1] || !e.saved[2] {
		t.Errorf("mira.yaml written %v", e.saved)
	}
}

// agreed is an env whose owner agreed, with its usage id.
func agreed(t *testing.T, now time.Time, ans answer) (*env, string) {
	t.Helper()
	e := newEnv(t, now, nil, ans)
	if err := e.r.Set(context.Background(), true); err != nil {
		t.Fatal(err)
	}
	id, _ := e.st.UsageID(context.Background())
	return e, id
}

// UR-06 Finished days go out once at the house's moment
func TestUR06_FinishedDaysGoOutOnceAtTheHousesMoment(t *testing.T) {
	e, id := agreed(t, day(0, 30), ok)
	e.count("2026-12-14", countSatellite, countLT1000)
	e.count("2026-12-15", countTelegram, countLT1000)
	e.run()
	e.waits()
	moment := e.r.moment(id, e.clk.Now())
	if moment.Hour() < 1 || moment.Hour() >= 5 {
		t.Fatalf("moment %v is not between 01:00 and 05:00", moment)
	}
	if moved := e.clk.AdvanceToNext(); !e.clk.Now().Equal(moment) {
		t.Fatalf("woke at %v (moved %v), want %v", e.clk.Now(), moved, moment)
	}
	c := e.next()
	if c.method != http.MethodPost || c.path != "/v1/usage" || c.report.Day != "2026-12-14" || c.report.ID != id || c.report.Turns.Satellite != 1 {
		t.Errorf("sent %+v", c)
	}
	e.waits()
	if d := e.days(); d["2026-12-14"] != nil || d["2026-12-15"][countTelegram] != 1 {
		t.Errorf("after sending: %v", d)
	}
	if last, _ := e.st.UsageLast(context.Background()); last == "" {
		t.Error("usage.last not set")
	}
	select {
	case c := <-e.calls:
		t.Errorf("sent twice: %+v", c)
	default:
	}
}

// UR-07 A lost connection, 429 and 5xx are tried again
func TestUR07_ALostConnection429And5xxAreTriedAgain(t *testing.T) {
	e, _ := agreed(t, day(6, 0), func(n int) (int, http.Header, string) {
		switch n {
		case 0:
			return http.StatusServiceUnavailable, nil, ""
		case 1:
			return http.StatusTooManyRequests, http.Header{"Retry-After": {"120"}}, ""
		}
		return http.StatusNoContent, nil, ""
	})
	e.count("2026-12-14", countSatellite)
	e.run()
	e.next() // the 503
	e.waits()
	if moved := e.clk.AdvanceToNext(); moved != time.Minute {
		t.Errorf("second try after %v, want 1m", moved)
	}
	e.next() // the 429
	e.waits()
	if moved := e.clk.AdvanceToNext(); moved != 120*time.Second {
		t.Errorf("third try after %v, want the named 2m", moved)
	}
	if c := e.next(); c.report.Day != "2026-12-14" {
		t.Errorf("third try %+v", c)
	}
	e.waits()
	if d := e.days(); len(d) != 0 {
		t.Errorf("after the 204: %v", d)
	}
	if !strings.Contains(e.log.String(), "usage report not sent, retrying") {
		t.Errorf("no trace of the retries:\n%s", e.log.String())
	}
}

// UR-08 A refused report is dropped with a warning
func TestUR08_ARefusedReportIsDroppedWithAWarning(t *testing.T) {
	e, _ := agreed(t, day(6, 0), func(int) (int, http.Header, string) {
		return http.StatusBadRequest, nil, "turns.satellite: not a number"
	})
	e.count("2026-12-14", countSatellite)
	e.run()
	e.next()
	e.waits()
	if d := e.days(); len(d) != 0 {
		t.Errorf("kept after a 400: %v", d)
	}
	log := e.log.String()
	for _, want := range []string{"level=WARN", "usage report refused", "day=2026-12-14", "HTTP 400", "turns.satellite: not a number"} {
		if !strings.Contains(log, want) {
			t.Errorf("the warning lacks %q:\n%s", want, log)
		}
	}
	select {
	case c := <-e.calls:
		t.Errorf("tried again: %+v", c)
	default:
	}
}

// UR-09 Days older than 7 are dropped, waiting days go out after a pause
func TestUR09_DaysOlderThan7AreDroppedWaitingDaysGoOutAfterAPause(t *testing.T) {
	e, _ := agreed(t, day(6, 0), ok)
	for _, d := range []string{"2026-12-06", "2026-12-12", "2026-12-13", "2026-12-14"} {
		e.count(d, countSatellite)
	}
	e.run()
	var sent []string
	for range 3 {
		sent = append(sent, e.next().report.Day)
	}
	if strings.Join(sent, " ") != "2026-12-12 2026-12-13 2026-12-14" {
		t.Errorf("sent %v, want the three days oldest first", sent)
	}
	e.waits()
	if d := e.days(); len(d) != 0 {
		t.Errorf("left: %v", d)
	}
	if !strings.Contains(e.log.String(), "usage report too old, dropped") || !strings.Contains(e.log.String(), "day=2026-12-06") {
		t.Errorf("no trace of the dropped day:\n%s", e.log.String())
	}
}

// UR-10 Withdrawing forgets the id at Mira Cloud too
func TestUR10_WithdrawingForgetsTheIDAtMiraCloudToo(t *testing.T) {
	ctx := context.Background()
	e, id := agreed(t, day(10, 0), func(n int) (int, http.Header, string) {
		if n == 0 {
			return http.StatusServiceUnavailable, nil, ""
		}
		return http.StatusNoContent, nil, ""
	})
	e.count("2026-12-14", countSatellite)
	if err := e.r.Set(ctx, false); err != nil {
		t.Fatal(err)
	}
	if d := e.days(); len(d) != 0 {
		t.Errorf("counts after withdrawing: %v", d)
	}
	if got, _ := e.st.UsageID(ctx); got != "" {
		t.Errorf("id after withdrawing: %q", got)
	}
	e.run()
	if c := e.next(); c.method != http.MethodDelete || c.path != "/v1/usage/"+id {
		t.Errorf("first call %+v", c)
	}
	e.waits()
	e.clk.AdvanceToNext()
	if c := e.next(); c.method != http.MethodDelete || c.path != "/v1/usage/"+id {
		t.Errorf("second call %+v", c)
	}
	<-e.log.Await("usage id forgotten at Mira Cloud")
	if f, _ := e.st.UsageForget(ctx); f != "" {
		t.Errorf("still to forget: %q", f)
	}
}

// UR-13 (the report's part) The versions the integration names go into the
// report; a value that is no version is left out with a log line, once.
func TestUR13_TheIntegrationsVersionsGoIntoTheReport(t *testing.T) {
	ctx := context.Background()
	e, _ := agreed(t, day(10, 0), ok)
	e.r.o.Facts = func(context.Context) (Facts, error) {
		f := facts()
		f.Integration, f.MusicAssistant = "", ""
		return f, nil
	}
	e.r.Versions("0.42.0", "2.7.3")
	v := e.r.View(ctx)
	if v.Report == nil || v.Report.Integration == nil || *v.Report.Integration != "0.42.0" ||
		v.Report.MusicAssistant == nil || *v.Report.MusicAssistant != "2.7.3" {
		t.Fatalf("report %+v", v.Report)
	}
	for range 2 {
		e.r.Versions("0.42.0 <script>", "")
	}
	v = e.r.View(ctx)
	if v.Report.Integration != nil || v.Report.MusicAssistant != nil {
		t.Errorf("kept %v %v", v.Report.Integration, v.Report.MusicAssistant)
	}
	if n := strings.Count(e.log.String(), "is no version"); n != 1 {
		t.Errorf("%d log lines for the bad version, want 1:\n%s", n, e.log.String())
	}
}

// UR-14 Without the parameters the versions are null
func TestUR14_WithoutTheParametersTheVersionsAreNull(t *testing.T) {
	e, _ := agreed(t, day(10, 0), ok)
	e.r.o.Facts = func(context.Context) (Facts, error) {
		f := facts()
		f.Integration, f.MusicAssistant = "", ""
		return f, nil
	}
	raw, err := json.Marshal(e.r.View(context.Background()).Report)
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(string(raw), `"integration":null`) || !strings.Contains(string(raw), `"music_assistant":null`) {
		t.Errorf("report %s", raw)
	}
}

// verified checks a call's JWT as Mira Cloud does (decision 22) and answers
// its public key and claims.
func verified(t *testing.T, c call) (ed25519.PublicKey, map[string]any) {
	t.Helper()
	parts := strings.Split(c.jwt, ".")
	if len(parts) != 3 {
		t.Fatalf("no JWT on %s %s: %q", c.method, c.path, c.jwt)
	}
	var h struct {
		Alg, Typ string
		JWK      struct{ Kty, Crv, X string }
	}
	raw, _ := base64.RawURLEncoding.DecodeString(parts[0])
	if err := json.Unmarshal(raw, &h); err != nil || h.Alg != "EdDSA" || h.Typ != "mira-usage+jwt" || h.JWK.Crv != "Ed25519" {
		t.Fatalf("header %s %v", raw, err)
	}
	x, _ := base64.RawURLEncoding.DecodeString(h.JWK.X)
	pub := ed25519.PublicKey(x)
	sig, _ := base64.RawURLEncoding.DecodeString(parts[2])
	if len(pub) != ed25519.PublicKeySize || !ed25519.Verify(pub, []byte(parts[0]+"."+parts[1]), sig) {
		t.Fatal("the signature does not verify")
	}
	var claims map[string]any
	raw, _ = base64.RawURLEncoding.DecodeString(parts[1])
	_ = json.Unmarshal(raw, &claims)
	sum := sha256.Sum256(c.body)
	if claims["htm"] != c.method || claims["htu"] != c.path || claims["bh"] != base64.RawURLEncoding.EncodeToString(sum[:]) ||
		claims["exp"].(float64)-claims["iat"].(float64) != 300 || claims["jti"] == "" || claims["sub"] != IDOf(pub) {
		t.Errorf("claims %v for %s %s", claims, c.method, c.path)
	}
	return pub, claims
}

// UR-15 Every call to Mira Cloud is signed with the house's usage key
func TestUR15_EveryCallToMiraCloudIsSignedWithTheHousesUsageKey(t *testing.T) {
	ctx := context.Background()
	e, id := agreed(t, day(6, 0), ok)
	seed, _ := e.st.UsageKey(ctx)
	key, err := keyOf(seed)
	if err != nil {
		t.Fatal(err)
	}
	if id != IDOf(key.Public().(ed25519.PublicKey)) {
		t.Fatalf("the usage id %s is not its key's", id)
	}
	e.count("2026-12-14", countSatellite)
	e.run()
	report := e.next()
	pub, claims := verified(t, report)
	if !pub.Equal(key.Public()) || claims["sub"] != id || report.report.ID != id {
		t.Errorf("the report is not signed by the house's key: %v", claims)
	}
	e.waits()
	// Withdrawing: the DELETE is signed with the old key, which then goes.
	if err := e.r.Set(ctx, false); err != nil {
		t.Fatal(err)
	}
	if k, _ := e.st.UsageKey(ctx); k != "" {
		t.Error("the key stays after withdrawing")
	}
	del := e.next()
	if pub, _ := verified(t, del); del.method != http.MethodDelete || del.path != "/v1/usage/"+id || !pub.Equal(key.Public()) {
		t.Errorf("the DELETE %s %s is not signed by the old key", del.method, del.path)
	}
	<-e.log.Await("usage id forgotten at Mira Cloud")
	if f, _ := e.st.UsageForget(ctx); f != "" {
		t.Errorf("the old key stays: %q", f)
	}
}
