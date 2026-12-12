package main

import (
	"context"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync"
	"testing"

	"github.com/miraassist/mira-app/internal/config"
	"github.com/miraassist/mira-app/internal/testsupport/logcap"
	"github.com/miraassist/mira-app/internal/ui"
)

// The page's scenarios of docs/spec/decision-models.feature (DM-40 to
// DM-45), against a server that answers as OpenRouter did on 2026-12-12.

// decisionList is OpenRouter's list asked with output_modalities=decisions,
// cut to two decision models and a generation model that a server not
// filtering would also give.
const decisionList = `{"data":[
 {"id":"typesafe/jev-1.14","context_length":262144,"pricing":{"prompt":"0.000000042","completion":"0"},
  "architecture":{"output_modalities":["decisions"]}},
 {"id":"perplexity/pplx-decider-flash-v1.3:free","context_length":262144,"pricing":{"prompt":"0","completion":"0"},
  "architecture":{"output_modalities":["decisions"]}},
 {"id":"google/gemini-flash","context_length":1048576,"architecture":{"output_modalities":["text"]}}]}`

// openRouterLike serves /api/v1/models and /api/v1/systemone; a key other
// than "gut" is refused as OpenRouter refuses it.
type openRouterLike struct {
	srv   *httptest.Server
	mu    sync.Mutex
	asked []string
	list  string
}

func newOpenRouterLike(t *testing.T) *openRouterLike {
	o := &openRouterLike{list: decisionList}
	o.srv = httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		o.mu.Lock()
		o.asked = append(o.asked, r.URL.RequestURI())
		list := o.list
		o.mu.Unlock()
		switch {
		case r.URL.Path == "/api/v1/models" && list == "":
			w.WriteHeader(http.StatusBadGateway)
		case r.URL.Path == "/api/v1/models":
			io.WriteString(w, list)
		case r.URL.Path == "/api/v1/systemone" && r.Header.Get("Authorization") != "Bearer gut":
			w.WriteHeader(http.StatusUnauthorized)
			io.WriteString(w, `{"error":{"message":"User not found.","code":401}}`)
		case r.URL.Path == "/api/v1/systemone":
			body, _ := io.ReadAll(r.Body)
			if !strings.Contains(string(body), `"check":{"instructions":"Is this a test?","type":"noul"}`) {
				w.WriteHeader(http.StatusBadRequest)
				return
			}
			io.WriteString(w, `{"model":"typesafe/jev-1.14-20261014","answers":{"check":{"type":"noul","noul":0.97}}}`)
		default:
			w.WriteHeader(http.StatusNotFound)
		}
	}))
	t.Cleanup(o.srv.Close)
	return o
}

func (o *openRouterLike) endpoint() string { return o.srv.URL + "/api/v1" }

func (o *openRouterLike) requests() []string {
	o.mu.Lock()
	defer o.mu.Unlock()
	return append([]string(nil), o.asked...)
}

// DM-40 Adding a decision model goes provider, kind, model, properties
func TestDM40_AddingADecisionModelGoesProviderKindModelProperties(t *testing.T) {
	// Given the page "Modelle" adding a model with the provider OpenRouter
	_, e, path := editApp(t)
	or := newOpenRouterLike(t)
	ctx := context.Background()
	// When "Art" is set to "Entscheidung"
	list := e.ModelList(ctx, ui.ModelRequest{Kind: config.KindDecision, Endpoint: or.endpoint(), Token: "gut"})
	// Then the model list is asked with output_modalities=decisions, and after a pick only privacy, parallel, fallback, context and timeout are shown
	if strings.Join(list.Models, ",") != "perplexity/pplx-decider-flash-v1.3:free,typesafe/jev-1.14" ||
		or.requests()[0] != "/api/v1/models?output_modalities=decisions" {
		t.Fatalf("list %+v, asked %v", list, or.requests())
	}
	// And saving writes kind decision with the model as picked
	temp := 0.3
	m := ui.ModelEdit{Kind: config.KindDecision, Endpoint: or.endpoint(), Model: "typesafe/jev-1.14", Privacy: "cloud",
		Token: "gut", ContextTokens: 262144, Temperature: &temp, ReasoningEffort: "low"}
	if err := e.SaveModel(ctx, "jev", m); err != nil {
		t.Fatal(err)
	}
	file := read(t, path)
	for _, want := range []string{"jev:", "kind: decision", "model: typesafe/jev-1.14", "context_tokens: 262144"} {
		if !strings.Contains(file, want) {
			t.Errorf("the file lacks %q:\n%s", want, file)
		}
	}
	if strings.Contains(file, "temperature") || strings.Contains(file, "reasoning_effort") {
		t.Errorf("generation settings written:\n%s", file)
	}
	if _, err := config.Parse([]byte(file), func(string) (string, bool) { return "x", true }); err != nil {
		t.Errorf("the file does not load: %v", err)
	}
	// main never becomes a decision model
	if err := e.SaveModel(ctx, "main", ui.ModelEdit{Kind: config.KindDecision, Endpoint: or.endpoint(), Model: "x", Privacy: "cloud"}); err == nil {
		t.Error("main was saved as a decision model")
	}
}

// DM-41 The check asks one small question
func TestDM41_TheCheckAsksOneSmallQuestion(t *testing.T) {
	// Given a decision model being added
	_, e, _ := editApp(t)
	or := newOpenRouterLike(t)
	ctx := context.Background()
	// When the page checks it
	ok := e.ModelCheck(ctx, ui.ModelRequest{Kind: config.KindDecision, Endpoint: or.endpoint(), Model: "typesafe/jev-1.14", Token: "gut"})
	// Then one request goes to <endpoint>/systemone with one yes/no question, and a 401 shows the message for a refused key
	if !ok.OK || or.requests()[0] != "/api/v1/systemone" {
		t.Fatalf("check %+v, asked %v", ok, or.requests())
	}
	bad := e.ModelCheck(ctx, ui.ModelRequest{Kind: config.KindDecision, Endpoint: or.endpoint(), Model: "typesafe/jev-1.14", Token: "falsch"})
	if bad.OK || bad.Reason != "bad_key" {
		t.Fatalf("refused key: %+v", bad)
	}
}

// DM-42 Context and price come from the list entry
func TestDM42_ContextAndPriceComeFromTheListEntry(t *testing.T) {
	// Given OpenRouter's list of decision models naming typesafe/jev-1.14 with context_length 262144 and pricing.prompt 0.000000042
	_, e, path := editApp(t)
	or := newOpenRouterLike(t)
	// When it is picked
	r := e.ModelCheck(context.Background(), ui.ModelRequest{Kind: config.KindDecision, Endpoint: or.endpoint(), Model: "typesafe/jev-1.14", Token: "gut"})
	// Then context_tokens is 262144, and "0,042 $ pro Million Eingabe-Token" is shown and not written into mira.yaml
	if !r.OK || r.ContextTokens != 262144 || r.PricePerMillion == nil || *r.PricePerMillion < 0.0419 || *r.PricePerMillion > 0.0421 {
		t.Fatalf("check %+v", r)
	}
	if strings.Contains(read(t, path), "price") {
		t.Error("a price was written")
	}
	free := e.ModelCheck(context.Background(), ui.ModelRequest{Kind: config.KindDecision, Endpoint: or.endpoint(), Model: "perplexity/pplx-decider-flash-v1.3:free", Token: "gut"})
	if free.PricePerMillion == nil || *free.PricePerMillion != 0 {
		t.Errorf("free model: %+v", free)
	}
}

// DM-43 No price, nothing shown
func TestDM43_NoPriceNothingShown(t *testing.T) {
	// Given a server whose list names no price for the model
	_, e, _ := editApp(t)
	or := newOpenRouterLike(t)
	or.list = `{"data":[{"id":"typesafe/jev-1.14"}]}`
	// When it is picked
	r := e.ModelCheck(context.Background(), ui.ModelRequest{Kind: config.KindDecision, Endpoint: or.endpoint(), Model: "typesafe/jev-1.14", Token: "gut"})
	// Then no price is shown, and nothing is written for it
	if !r.OK || r.PricePerMillion != nil {
		t.Fatalf("check %+v", r)
	}
}

// DM-44 The list shows the kind
func TestDM44_TheListShowsTheKind(t *testing.T) {
	// Given a generation model and a decision model in mira.yaml
	a, _, _ := editApp(t)
	a.cfg.Models["jev"] = config.LLM{Kind: config.KindDecision, BaseURL: "http://j/v1", Model: "m", Privacy: config.PrivacyCloud}
	// When the page lists the models
	infos := a.modelInfos(context.Background(), nil)
	// Then each shows its kind
	kinds := map[string]string{}
	for _, m := range infos {
		kinds[m.Name] = m.Kind
	}
	if kinds["main"] != "" || kinds["jev"] != config.KindDecision {
		t.Fatalf("kinds %v", kinds)
	}
}

// DM-45 A list that cannot be fetched leaves the text field
func TestDM45_AListThatCannotBeFetchedLeavesTheTextField(t *testing.T) {
	// Given the server's list fails
	a, e, _ := editApp(t)
	log, lines := logcap.Logger()
	a.log = log
	or := newOpenRouterLike(t)
	or.list = ""
	// When "Art" is set to "Entscheidung"
	r := e.ModelList(context.Background(), ui.ModelRequest{Kind: config.KindDecision, Endpoint: or.endpoint(), Token: "gut"})
	// Then the model is a text field, and the log names the URL and the error
	if r.Error == "" || len(r.Models) != 0 {
		t.Fatalf("list %+v", r)
	}
	if lines.Line("the decision models could not be listed", "endpoint="+or.endpoint(), "502") == "" {
		t.Errorf("no log line:\n%s", lines)
	}
}
