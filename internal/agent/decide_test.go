package agent

import (
	"context"
	"encoding/json"
	"errors"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	"github.com/miraassist/mira-app/internal/clock"
	"github.com/miraassist/mira-app/internal/config"
	"github.com/miraassist/mira-app/internal/decide"
	"github.com/miraassist/mira-app/internal/i18n"
	"github.com/miraassist/mira-app/internal/llm"
	"github.com/miraassist/mira-app/internal/store"
	"gopkg.in/yaml.v3"
)

// The building block's scenarios (docs/spec/decision-models.feature, DM-1x
// to DM-3x): a decision model "jev" behind a System One server the test
// controls, main the env's fake generation model.

// tried is the answer as tried at OpenRouter on 2026-12-12
// (decision-models.md, The protocol).
const tried = `{"model":"typesafe/jev-1.14-20261014","answers":{` +
	`"brought_up":{"type":"noul","noul":0.98},` +
	`"mood":{"type":"choice","choice":"positive","probabilities":{"positive":1,"neutral":0,"negative":0},"confidence":1},` +
	`"detail":{"type":"score","score":1.67,"legend":{"0":"ein Wort","1":"ein kurzer Satz","2":"mehrere Details"},"probabilities":{"0":0,"1":0.33,"2":0.67},"confidence":0.5}},` +
	`"usage":{"input_tokens":431,"output_tokens":72,"cost":0.000018102,"is_byok":false},"id":"gen-dec-x","provider":"TypeSafe"}`

func threeQuestions() decide.Request {
	return decide.Request{State: "Gesprächsthema: Urlaub am Meer. Antwort: Wir fahren im Juli nach Sylt.",
		Questions: map[string]decide.Question{
			"brought_up": {Kind: decide.YesNo, Instructions: "Hat die Antwort das Thema aufgegriffen?"},
			"mood": {Kind: decide.Choice, Instructions: "Welche Stimmung?",
				Options: map[string]string{"positive": "freudig", "neutral": "sachlich", "negative": "genervt"}},
			"detail": {Kind: decide.Score, Instructions: "Wie ausführlich?", Levels: []string{"ein Wort", "ein kurzer Satz", "mehrere Details"}},
		}}
}

// sysOne is a System One server: answer says what each request gets.
type sysOne struct {
	srv    *httptest.Server
	mu     sync.Mutex
	bodies []map[string]any
	auth   []string
	paths  []string
	n      atomic.Int32
}

func newSysOne(t *testing.T, answer func(n int32, w http.ResponseWriter, r *http.Request)) *sysOne {
	s := &sysOne{}
	s.srv = httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		raw, _ := io.ReadAll(r.Body)
		var body map[string]any
		json.Unmarshal(raw, &body)
		s.mu.Lock()
		s.bodies, s.auth, s.paths = append(s.bodies, body), append(s.auth, r.Header.Get("Authorization")), append(s.paths, r.URL.Path)
		s.mu.Unlock()
		answer(s.n.Add(1), w, r)
	}))
	t.Cleanup(s.srv.Close)
	return s
}

func answerWith(status int, body string) func(int32, http.ResponseWriter, *http.Request) {
	return func(_ int32, w http.ResponseWriter, _ *http.Request) {
		w.WriteHeader(status)
		w.Write([]byte(body))
	}
}

// withJev gives the env the decision model jev on srv, its client on clk.
func withJev(t *testing.T, e *env, srv *sysOne, clk clock.Clock, set func(*config.LLM)) {
	t.Helper()
	jev := config.LLM{Kind: config.KindDecision, BaseURL: srv.srv.URL + "/api/v1", Model: "typesafe/jev-1.14",
		APIKey: "geheim", Privacy: config.PrivacyCloud, Parallel: 4}
	if set != nil {
		set(&jev)
	}
	e.cfg.Models["jev"] = jev
	client := llm.New(llm.Options{BaseURL: jev.BaseURL, APIKey: jev.APIKey, Model: jev.Model, MaxRetries: 2,
		Clock: clk, Log: e.rt.log})
	models := e.opts.Models
	e.opts.Models = func(name string) (Chatter, config.LLM, bool) {
		if name == "jev" {
			return client, e.cfg.Models["jev"], true
		}
		return models(name)
	}
	e.restart(t)
}

func useJev(e *env, use string) {
	agents(e, use+": { model: jev }")
}

// agents sets the entries under agents.
func agents(e *env, yml string) {
	if err := yaml.Unmarshal([]byte(yml), &e.cfg.Agents); err != nil {
		panic(err)
	}
}

// DM-20 A decision model answers the three types in one request
func TestDM20_ADecisionModelAnswersTheThreeTypesInOneRequest(t *testing.T) {
	// Given a decision model whose server answers as tried at OpenRouter
	e := setup(t)
	srv := newSysOne(t, answerWith(200, tried))
	withJev(t, e, srv, clock.NewFake(e.clk.Now()), nil)
	useJev(e, "test.decide")
	// When a decision asks a yes/no, a choice and a score question on a state
	res, err := e.rt.Decide(context.Background(), "test.decide", threeQuestions(), CallContext{Origin: FromCode})
	if err != nil {
		t.Fatal(err)
	}
	// Then one request goes to <endpoint>/systemone with the token, the model, the state and the three questions
	if srv.n.Load() != 1 || srv.paths[0] != "/api/v1/systemone" || srv.auth[0] != "Bearer geheim" {
		t.Fatalf("requests %d, paths %v, auth %v", srv.n.Load(), srv.paths, srv.auth)
	}
	body := srv.bodies[0]
	qs, _ := body["questions"].(map[string]any)
	mood, _ := qs["mood"].(map[string]any)
	detail, _ := qs["detail"].(map[string]any)
	if body["model"] != "typesafe/jev-1.14" || !strings.HasPrefix(body["state"].(string), "Gesprächsthema") || len(qs) != 3 ||
		mood["type"] != "choice" || len(mood["criteria"].(map[string]any)) != 3 || len(detail["criteria"].([]any)) != 3 {
		t.Fatalf("body %v", body)
	}
	// And the answer gives the probability of yes, the chosen option with a probability per option, and the expected level with a probability per level
	a := res.Answers
	if a["brought_up"].Yes != 0.98 || a["mood"].Choice != "positive" || a["mood"].Options["positive"] != 1 ||
		a["detail"].Score != 1.67 || len(a["detail"].Levels) != 3 || a["detail"].Levels[2] != 0.67 {
		t.Fatalf("answers %+v", a)
	}
	// And it names the model that answered, the input tokens and the cost
	if res.Model != "typesafe/jev-1.14-20261014" || res.InputTokens != 431 || res.Cost == nil || *res.Cost != 0.000018102 {
		t.Fatalf("result %+v", res)
	}
}

// DM-21 A state as JSON goes as an object
func TestDM21_AStateAsJSONGoesAsAnObject(t *testing.T) {
	// Given a decision asked on a state that is a value, not a text
	e := setup(t)
	srv := newSysOne(t, answerWith(200, `{"answers":{"u":{"type":"noul","noul":0.53}}}`))
	withJev(t, e, srv, clock.NewFake(e.clk.Now()), nil)
	useJev(e, "test.decide")
	req := decide.Request{State: map[string]any{"licht": "an", "uhrzeit": "03:00"},
		Questions: map[string]decide.Question{"u": {Kind: decide.YesNo, Instructions: "Ist das ungewöhnlich?"}}}
	// When the request goes out
	if _, err := e.rt.Decide(context.Background(), "test.decide", req, CallContext{}); err != nil {
		t.Fatal(err)
	}
	// Then state is a JSON object
	if st, ok := srv.bodies[0]["state"].(map[string]any); !ok || st["licht"] != "an" {
		t.Fatalf("state %#v", srv.bodies[0]["state"])
	}
}

// DM-22 A generation model answers a decision with structured JSON
func TestDM22_AGenerationModelAnswersADecisionWithStructuredJSON(t *testing.T) {
	// Given a decision use that names the generation model main
	e := setup(t)
	e.main.steps = []step{{text: `{"brought_up":true,"detail":2,"mood":"neutral"}`}}
	// When it asks a yes/no, a choice and a score question
	res, err := e.rt.Decide(context.Background(), "test.decide", threeQuestions(), CallContext{})
	if err != nil {
		t.Fatal(err)
	}
	// Then one chat request goes out with a strict schema built from the questions
	if len(e.main.reqs) != 1 || e.main.lastReq().ResponseFormat == nil {
		t.Fatalf("requests %d", len(e.main.reqs))
	}
	format, _ := json.Marshal(e.main.lastReq().ResponseFormat)
	for _, want := range []string{`"brought_up":{"type":"boolean"}`, `"enum":["negative","neutral","positive"]`, `"enum":[0,1,2]`} {
		if !strings.Contains(string(format), want) {
			t.Errorf("schema lacks %s: %s", want, format)
		}
	}
	// And what the model chose gets probability 1, the rest 0
	a := res.Answers
	if a["brought_up"].Yes != 1 || a["mood"].Options["neutral"] != 1 || a["mood"].Options["positive"] != 0 ||
		a["detail"].Score != 2 || a["detail"].Levels[2] != 1 || a["detail"].Levels[0] != 0 || !res.Generated {
		t.Fatalf("answers %+v", res)
	}
	// And the log line says the decision was answered by a generation model
	if e.logs.Line("decision answered by a generation model", "use=test.decide") == "" {
		t.Errorf("no log line:\n%s", e.logs)
	}
}

// DM-23 A decision waits for a free request of its model
func TestDM23_ADecisionWaitsForAFreeRequestOfItsModel(t *testing.T) {
	// Given a decision model with parallel 1 that is answering one decision
	e := setup(t)
	entered, gate := make(chan struct{}, 2), make(chan struct{})
	var atOnce, most atomic.Int32
	srv := newSysOne(t, func(_ int32, w http.ResponseWriter, _ *http.Request) {
		n := atOnce.Add(1)
		defer atOnce.Add(-1)
		if n > most.Load() {
			most.Store(n)
		}
		entered <- struct{}{}
		<-gate
		w.Write([]byte(`{"answers":{"u":{"type":"noul","noul":0.5}}}`))
	})
	withJev(t, e, srv, clock.NewFake(e.clk.Now()), func(m *config.LLM) { m.Parallel = 1 })
	useJev(e, "test.decide")
	req := decide.Request{State: "x", Questions: map[string]decide.Question{"u": {Kind: decide.YesNo, Instructions: "y?"}}}
	done := make(chan error, 2)
	go func() { _, err := e.rt.Decide(context.Background(), "test.decide", req, CallContext{}); done <- err }()
	<-entered
	// When a second decision asks it
	waiting := e.logs.Await("a run waits for a place at its model", "model=jev")
	go func() { _, err := e.rt.Decide(context.Background(), "test.decide", req, CallContext{}); done <- err }()
	<-waiting
	// Then the second request goes out only after the first answer
	if srv.n.Load() != 1 {
		t.Fatalf("%d requests while the first is answered", srv.n.Load())
	}
	close(gate)
	for range 2 {
		if err := <-done; err != nil {
			t.Fatal(err)
		}
	}
	if srv.n.Load() != 2 || most.Load() != 1 {
		t.Fatalf("requests %d, at once %d", srv.n.Load(), most.Load())
	}
}

// DM-30 A 5xx is tried again, bounded
func TestDM30_A5xxIsTriedAgainBounded(t *testing.T) {
	// Given a decision model whose server answers 503 twice, then the answer
	e := setup(t)
	srv := newSysOne(t, func(n int32, w http.ResponseWriter, _ *http.Request) {
		if n <= 2 {
			w.WriteHeader(http.StatusServiceUnavailable)
			w.Write([]byte(`{"error":"down"}`))
			return
		}
		w.Write([]byte(`{"answers":{"u":{"type":"noul","noul":0.9}}}`))
	})
	clk := clock.NewFake(e.clk.Now())
	withJev(t, e, srv, clk, nil)
	useJev(e, "test.decide")
	req := decide.Request{State: "x", Questions: map[string]decide.Question{"u": {Kind: decide.YesNo, Instructions: "y?"}}}
	// When a decision asks it
	done := make(chan error, 1)
	go func() { _, err := e.rt.Decide(context.Background(), "test.decide", req, CallContext{}); done <- err }()
	for range 2 {
		<-clk.AwaitWaiters(1)
		clk.AdvanceToNext()
	}
	// Then the third attempt gives the answer, and each further attempt wrote a warning with attempt n of 3
	if err := <-done; err != nil || srv.n.Load() != 3 {
		t.Fatalf("err %v, attempts %d", err, srv.n.Load())
	}
	if e.logs.Line("model call failed, trying again", "model=typesafe/jev-1.14", "attempt=2") == "" {
		t.Errorf("no warning:\n%s", e.logs)
	}
}

// DM-31 A 429 with a named wait waits that long
func TestDM31_A429WithANamedWaitWaitsThatLong(t *testing.T) {
	// Given a decision model whose server answers 429 with Retry-After 2, then the answer
	e := setup(t)
	srv := newSysOne(t, func(n int32, w http.ResponseWriter, _ *http.Request) {
		if n == 1 {
			w.Header().Set("Retry-After", "2")
			w.WriteHeader(http.StatusTooManyRequests)
			return
		}
		w.Write([]byte(`{"answers":{"u":{"type":"noul","noul":0.9}}}`))
	})
	clk := clock.NewFake(e.clk.Now())
	withJev(t, e, srv, clk, nil)
	useJev(e, "test.decide")
	req := decide.Request{State: "x", Questions: map[string]decide.Question{"u": {Kind: decide.YesNo, Instructions: "y?"}}}
	// When a decision asks it on a clock the test controls
	done := make(chan error, 1)
	go func() { _, err := e.rt.Decide(context.Background(), "test.decide", req, CallContext{}); done <- err }()
	<-clk.AwaitWaiters(1)
	waited := clk.AdvanceToNext()
	// Then the second attempt goes out after 2 s on that clock
	if err := <-done; err != nil || waited != 2*time.Second || srv.n.Load() != 2 {
		t.Fatalf("err %v, waited %s, attempts %d", err, waited, srv.n.Load())
	}
}

// DM-32 A refused key ends at once
func TestDM32_ARefusedKeyEndsAtOnce(t *testing.T) {
	// Given a decision model whose server answers 401
	e := setup(t)
	srv := newSysOne(t, answerWith(401, `{"error":{"message":"User not found.","code":401}}`))
	withJev(t, e, srv, clock.NewFake(e.clk.Now()), nil)
	useJev(e, "test.decide")
	// When a decision asks it
	_, err := e.rt.Decide(context.Background(), "test.decide", threeQuestions(), CallContext{})
	// Then there is one attempt, and the caller's error says the key was refused and names the model
	if srv.n.Load() != 1 || err == nil || llm.Cause(err) != llm.CauseKey || !strings.Contains(err.Error(), "jev") {
		t.Fatalf("attempts %d, err %v", srv.n.Load(), err)
	}
}

// DM-33 A wrong request ends at once with the server's message
func TestDM33_AWrongRequestEndsAtOnceWithTheServersMessage(t *testing.T) {
	// Given a decision model whose server answers 400 "Model typesafe/jev-9 does not exist"
	e := setup(t)
	srv := newSysOne(t, answerWith(400, `{"error":{"message":"Model typesafe/jev-9 does not exist","code":400}}`))
	withJev(t, e, srv, clock.NewFake(e.clk.Now()), nil)
	useJev(e, "test.decide")
	// When a decision asks it
	_, err := e.rt.Decide(context.Background(), "test.decide", threeQuestions(), CallContext{})
	// Then there is one attempt, and the caller's error carries the message and names the model
	if srv.n.Load() != 1 || err == nil || !strings.Contains(err.Error(), "Model typesafe/jev-9 does not exist") ||
		!strings.Contains(err.Error(), "model jev") {
		t.Fatalf("attempts %d, err %v", srv.n.Load(), err)
	}
}

// DM-34 An answer that cannot be read names the question
func TestDM34_AnAnswerThatCannotBeReadNamesTheQuestion(t *testing.T) {
	// Given a decision model whose server answers 200 without an answer to one of the questions
	e := setup(t)
	srv := newSysOne(t, answerWith(200, `{"answers":{"brought_up":{"type":"noul","noul":0.9},"mood":{"type":"choice","choice":"positive","probabilities":{"positive":1}}}}`))
	withJev(t, e, srv, clock.NewFake(e.clk.Now()), nil)
	useJev(e, "test.decide")
	// When a decision asks it
	_, err := e.rt.Decide(context.Background(), "test.decide", threeQuestions(), CallContext{})
	// Then the caller's error says the answer is not readable and names the model, the question and the start of the body
	if err == nil || llm.Cause(err) != llm.CauseUnreadable || !strings.Contains(err.Error(), `question "detail": no answer`) ||
		!strings.Contains(err.Error(), "model jev") || !strings.Contains(err.Error(), `answer: {"answers":{"brought_up"`) {
		t.Fatalf("err %v", err)
	}
}

// DM-35 An answer of another type than asked is not readable
func TestDM35_AnAnswerOfAnotherTypeThanAskedIsNotReadable(t *testing.T) {
	// Given a decision model whose server answers a choice question with a noul answer
	e := setup(t)
	srv := newSysOne(t, answerWith(200, `{"answers":{"mood":{"type":"noul","noul":0.9}}}`))
	withJev(t, e, srv, clock.NewFake(e.clk.Now()), nil)
	useJev(e, "test.decide")
	req := decide.Request{State: "x", Questions: map[string]decide.Question{"mood": threeQuestions().Questions["mood"]}}
	// When a decision asks it
	_, err := e.rt.Decide(context.Background(), "test.decide", req, CallContext{})
	// Then the caller's error says the answer is not readable and names the question
	if err == nil || llm.Cause(err) != llm.CauseUnreadable || !strings.Contains(err.Error(), `question "mood": asked choice, answered "noul"`) {
		t.Fatalf("err %v", err)
	}
}

// DM-36 A failed decision model takes its fallback
func TestDM36_AFailedDecisionModelTakesItsFallback(t *testing.T) {
	// Given a decision model with fallback main whose server answers 503 three times
	e := setup(t)
	srv := newSysOne(t, answerWith(503, `{"error":"down"}`))
	clk := clock.NewFake(e.clk.Now())
	withJev(t, e, srv, clk, func(m *config.LLM) { m.Fallback = config.MainModel })
	useJev(e, "test.decide")
	e.main.steps = []step{{text: `{"u":false}`}}
	req := decide.Request{State: "x", Questions: map[string]decide.Question{"u": {Kind: decide.YesNo, Instructions: "y?"}}}
	// When a decision asks it
	type out struct {
		res decide.Result
		err error
	}
	done := make(chan out, 1)
	go func() {
		r, err := e.rt.Decide(context.Background(), "test.decide", req, CallContext{})
		done <- out{r, err}
	}()
	for range 2 {
		<-clk.AwaitWaiters(1)
		clk.AdvanceToNext()
	}
	got := <-done
	// Then main answers it with structured JSON, and the log names main and that it was a fallback from the decision model
	if got.err != nil || !got.res.Generated || srv.n.Load() != 3 || len(e.main.reqs) != 1 {
		t.Fatalf("result %+v, err %v, attempts %d", got.res, got.err, srv.n.Load())
	}
	if e.logs.Line("decision answered", "model=main", "fallback_from=jev") == "" {
		t.Errorf("no log line:\n%s", e.logs)
	}
}

// DM-37 A local decision use never falls back to a cloud model
func TestDM37_ALocalDecisionUseNeverFallsBackToACloudModel(t *testing.T) {
	// Given a decision use with privacy local, its local decision model failing, its fallback a cloud model
	e := setup(t)
	srv := newSysOne(t, answerWith(400, `{"error":{"message":"bad","code":400}}`))
	withJev(t, e, srv, clock.NewFake(e.clk.Now()), func(m *config.LLM) { m.Privacy, m.Fallback = config.PrivacyLocal, "smart" })
	agents(e, "test.decide: { model: jev, privacy: local }")
	// When it asks a decision
	_, err := e.rt.Decide(context.Background(), "test.decide", threeQuestions(), CallContext{})
	// Then the fallback is skipped, and the caller's error names the local model
	if err == nil || !strings.Contains(err.Error(), "models jev)") || len(e.smart.reqs) != 0 {
		t.Fatalf("err %v, smart asked %d", err, len(e.smart.reqs))
	}
}

// DM-38 Errors never carry the token
func TestDM38_ErrorsNeverCarryTheToken(t *testing.T) {
	// Given a decision model whose server fails in any way
	e := setup(t)
	srv := newSysOne(t, answerWith(400, `{"error":{"message":"bad","code":400}}`))
	withJev(t, e, srv, clock.NewFake(e.clk.Now()), nil)
	useJev(e, "test.decide")
	// When the error and its log lines are written
	_, err := e.rt.Decide(context.Background(), "test.decide", threeQuestions(), CallContext{})
	// Then they name the model, the endpoint and the start of the state, and not the token
	if err == nil || strings.Contains(err.Error(), "geheim") || strings.Contains(e.logs.String(), "geheim") {
		t.Fatalf("token in err %v or log", err)
	}
	line := e.logs.Line("decision failed", "use=test.decide", "models=jev")
	if !strings.Contains(err.Error(), srv.srv.URL) || !strings.Contains(line, "Gesprächsthema") {
		t.Fatalf("err %v\nline %s", err, line)
	}
}

// A generation agent never runs on a decision model (decision 3).
func TestAGenerationRunRefusesADecisionModel(t *testing.T) {
	e := setup(t)
	srv := newSysOne(t, answerWith(200, tried))
	withJev(t, e, srv, clock.NewFake(e.clk.Now()), nil)
	_, err := e.rt.Call(context.Background(), Spec{Name: "x", Model: "jev", Profile: Isolated, Instructions: "i"}, "in", CallContext{})
	if err == nil || !strings.Contains(err.Error(), "jev is a decision model") || srv.n.Load() != 0 {
		t.Fatalf("err %v, requests %d", err, srv.n.Load())
	}
}

// Pictures go as image_url parts of the state (decision 14); a generation
// model takes none (decision 17).
func TestPicturesGoAsImageParts(t *testing.T) {
	e := setup(t)
	srv := newSysOne(t, answerWith(200, `{"answers":{"red":{"type":"noul","noul":0.98}}}`))
	withJev(t, e, srv, clock.NewFake(e.clk.Now()), nil)
	useJev(e, "test.decide")
	req := decide.Request{State: "Ein Bild der Türkamera.", Pictures: []decide.Picture{{MIME: "image/png", Data: []byte{1, 2, 3}}},
		Questions: map[string]decide.Question{"red": {Kind: decide.YesNo, Instructions: "Ist das Bild rot?"}}}
	if _, err := e.rt.Decide(context.Background(), "test.decide", req, CallContext{}); err != nil {
		t.Fatal(err)
	}
	parts, _ := srv.bodies[0]["state"].([]any)
	img, _ := parts[1].(map[string]any)
	if len(parts) != 2 || parts[0] != "Ein Bild der Türkamera." || img["type"] != "image_url" ||
		img["image_url"].(map[string]any)["url"] != "data:image/png;base64,AQID" {
		t.Fatalf("state %#v", srv.bodies[0]["state"])
	}
	_, err := e.rt.Decide(context.Background(), "other.use", req, CallContext{})
	if err == nil || !strings.Contains(err.Error(), "model main takes no pictures") || len(e.main.reqs) != 0 {
		t.Fatalf("err %v", err)
	}
	req.Pictures[0].MIME = "application/pdf"
	if _, err := e.rt.Decide(context.Background(), "test.decide", req, CallContext{}); err == nil ||
		!strings.Contains(err.Error(), `an attachment of type "application/pdf"`) || srv.n.Load() != 1 {
		t.Fatalf("err %v", err)
	}
}

// DecideOn asks only a decision model (decision 11).
func TestDecideOnRefusesAGenerationModel(t *testing.T) {
	e := setup(t)
	_, err := e.rt.DecideOn(context.Background(), "main", threeQuestions(), CallContext{})
	if !errors.Is(err, ErrNotDecision) {
		t.Fatalf("err %v", err)
	}
}

var _ = store.AgentRun{}

// jevModel gives the env's config the decision model jev, without a server.
func jevModel(e *env) {
	e.cfg.Models["jev"] = config.LLM{Kind: config.KindDecision, BaseURL: "http://jev/v1", Model: "m", Privacy: config.PrivacyCloud}
}

// DM-10 A conversation that names a decision model does not start
func TestDM10_AConversationThatNamesADecisionModelDoesNotStart(t *testing.T) {
	// Given conversation.voice names the decision model jev
	e := setup(t)
	jevModel(e)
	// When Mira starts
	problems := e.fromYAML(t, "agents:\n  conversation.voice: { model: jev }\n")
	// Then conversation.voice is a problem in Repairs naming the agent and jev, and Mira starts all the same
	if len(problems) != 1 || problems[0].Agent != "conversation.voice" ||
		problems[0].Text(i18n.DE) != "„jev“ ist ein Entscheidungsmodell; dieser Agent schreibt Texte und nimmt main. Nimm ein Modell, das Texte schreibt." {
		t.Fatalf("problems %+v", problems)
	}
	agents(e, "conversation.voice: { model: jev }")
	if got := e.cfg.ModelFor("conversation.voice"); got != config.MainModel {
		t.Fatalf("conversation.voice takes %s", got)
	}
}

// DM-11 A skill's agent that names a decision model does not start
func TestDM11_ASkillsAgentThatNamesADecisionModelDoesNotStart(t *testing.T) {
	// Given a skill's YAML agent names the decision model jev
	e := setup(t)
	jevModel(e)
	def := config.AgentDef{Description: "d", Instructions: "i", Model: "jev"}
	// When the skill loads
	problems := e.rt.RegisterDefined([]Defined{{Name: "zusammenfassen", Skill: "notizen", Def: def}}, e.cfg.Model)
	// Then the agent is a problem naming the agent and jev
	if len(problems) != 1 || problems[0].Agent != "zusammenfassen" || !strings.Contains(problems[0].Text(i18n.EN), `"jev" is a decision model`) {
		t.Fatalf("problems %+v", problems)
	}
	if _, ok := e.rt.lookup("zusammenfassen"); ok {
		t.Fatal("the agent was registered")
	}
}

// DM-12 A decision use takes either kind
func TestDM12_ADecisionUseTakesEitherKind(t *testing.T) {
	// Given a decision use names the decision model jev, and another names the generation model main
	codeAgents = append(codeAgents, "test.decide", "test.decide2")
	decisionUses = []string{"test.decide", "test.decide2"}
	t.Cleanup(func() { codeAgents, decisionUses = codeAgents[:len(codeAgents)-2], nil })
	e := setup(t)
	jevModel(e)
	// When Mira starts
	problems := e.fromYAML(t, "agents:\n  test.decide: { model: jev }\n  test.decide2: { model: main }\n")
	// Then both start without a problem
	if len(problems) != 0 {
		t.Fatalf("problems %+v", problems)
	}
}
