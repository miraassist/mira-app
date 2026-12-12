package haconv

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http/httptest"
	"testing"

	"github.com/miraassist/mira-app/internal/agent"
	"github.com/miraassist/mira-app/internal/clock"
	"github.com/miraassist/mira-app/internal/decide"
	"github.com/miraassist/mira-app/internal/llm"
	"github.com/miraassist/mira-app/internal/store"
	"github.com/miraassist/mira-app/internal/store/storetest"
)

// docs/spec/decision-models.md, step 4: the service's side of Home
// Assistant's decision tasks (DM-50 to DM-53).

func evalServer(t *testing.T, evaluate Evaluate) *httptest.Server {
	t.Helper()
	st, err := store.Open(context.Background(), store.Options{Path: storetest.Path(t), Clock: clock.Real().Now})
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { st.Close() })
	srv := httptest.NewServer(New(Options{Token: "secret", Conversation: &fakeConversation{}, Store: st,
		AITaskModels: func() []StatusModel {
			return []StatusModel{{Name: "jev", Model: "typesafe/jev-1.14", Privacy: "cloud", Kind: "decision"}}
		}, Evaluate: evaluate}))
	t.Cleanup(srv.Close)
	return srv
}

const threeHA = `{"model":"jev","task_name":"Gespräch","state":"Wir fahren nach Sylt.","questions":{
 "brought_up":{"type":"noul","instructions":"Thema aufgegriffen?"},
 "mood":{"type":"choice","instructions":"Stimmung?","criteria":{"positive":"freudig","neutral":"sachlich","negative":"genervt"}},
 "detail":{"type":"score","instructions":"Wie ausführlich?","criteria":["ein Wort","ein Satz","mehrere Details"]}}}`

// DM-50 The status names the decision models
func TestDM50_TheStatusNamesTheDecisionModels(t *testing.T) {
	// Given mira.yaml has main and the decision model jev
	srv := evalServer(t, nil)
	// When the integration asks GET /v1/status
	_, status := do(t, srv, "GET", "/v1/status", "secret", "")
	// Then ai_task_models lists jev as a decision model with its model and privacy
	// (the field of generation-tasks.md, decision 4)
	if got := fmt.Sprint(status["ai_task_models"]); got != "[map[kind:decision model:typesafe/jev-1.14 name:jev privacy:cloud]]" {
		t.Errorf("ai_task_models %s", got)
	}
	// Without models the list is empty, not missing.
	srv2, _, _ := setup(t)
	if _, status := do(t, srv2, "GET", "/v1/status", "secret", ""); fmt.Sprint(status["ai_task_models"]) != "[]" {
		t.Errorf("without: %v", status["ai_task_models"])
	}
}

// DM-51 POST /v1/evaluate answers in Home Assistant's form
func TestDM51_POSTv1EvaluateAnswersInHomeAssistantsForm(t *testing.T) {
	// Given the decision model jev answering as tried at OpenRouter
	var got decide.Request
	srv := evalServer(t, func(_ context.Context, name string, req decide.Request) (decide.Result, error) {
		got = req
		return decide.Result{Model: "typesafe/jev-1.14-20261014", Answers: map[string]decide.Answer{
			"brought_up": {Kind: decide.YesNo, Yes: 0.98},
			"mood":       {Kind: decide.Choice, Choice: "positive", Options: map[string]float64{"positive": 1, "neutral": 0, "negative": 0}},
			"detail":     {Kind: decide.Score, Score: 1.67, Levels: []float64{0, 0.33, 0.67}},
		}}, nil
	})
	// When POST /v1/evaluate asks a noul, a choice and a score question
	code, out := do(t, srv, "POST", "/v1/evaluate", "secret", threeHA)
	// Then the answer has noul as a probability, choice with its probabilities, and score with its probabilities as a list by level
	if code != 200 {
		t.Fatalf("code %d %v", code, out)
	}
	raw, _ := json.Marshal(out["answers"])
	want := `{"brought_up":{"noul":0.98,"type":"noul"},"detail":{"probabilities":[0,0.33,0.67],"score":1.67,"type":"score"},` +
		`"mood":{"choice":"positive","probabilities":{"negative":0,"neutral":0,"positive":1},"type":"choice"}}`
	if string(raw) != want {
		t.Errorf("answers\n got %s\nwant %s", raw, want)
	}
	if got.State != "Wir fahren nach Sylt." || len(got.Questions["detail"].Levels) != 3 || got.Questions["mood"].Options["neutral"] != "sachlich" {
		t.Errorf("request %+v", got)
	}
	// A state that is a value, and a picture, reach the block as such.
	code, _ = do(t, srv, "POST", "/v1/evaluate", "secret", `{"model":"jev","task_name":"x","state":{"licht":"an"},`+
		`"questions":{"u":{"type":"noul","instructions":"y?"}},"pictures":[{"mime_type":"image/png","data":"AQID"}]}`)
	if st, ok := got.State.(map[string]any); code != 200 || !ok || st["licht"] != "an" || len(got.Pictures) != 1 || string(got.Pictures[0].Data) != "\x01\x02\x03" {
		t.Errorf("code %d, request %+v", code, got)
	}
}

// DM-52 POST /v1/evaluate refuses what it cannot ask
func TestDM52_POSTv1EvaluateRefusesWhatItCannotAsk(t *testing.T) {
	// Given a model main of kind generation, and questions with a choice without criteria
	asked := 0
	srv := evalServer(t, func(_ context.Context, name string, req decide.Request) (decide.Result, error) {
		asked++
		return decide.Result{}, fmt.Errorf("model %q: %w", name, agent.ErrNotDecision)
	})
	// When POST /v1/evaluate names main, and then jev with those questions
	code, out := do(t, srv, "POST", "/v1/evaluate", "secret", `{"model":"main","task_name":"x","questions":{"u":{"type":"noul","instructions":"y?"}}}`)
	if code != 404 || out["error"] != `"main" is not one of Mira's decision models` {
		t.Errorf("main: %d %v", code, out)
	}
	code, out = do(t, srv, "POST", "/v1/evaluate", "secret", `{"model":"jev","task_name":"x","questions":{"mood":{"type":"choice","instructions":"y?"}}}`)
	// Then the first is 404 naming main, the second 400 naming the question
	if code != 400 || asked != 1 || out["error"] != `question "mood": criteria of a choice must be a map of options` {
		t.Errorf("no criteria: %d %v, asked %d", code, out, asked)
	}
	// A PDF is no picture.
	code, out = do(t, srv, "POST", "/v1/evaluate", "secret", `{"model":"jev","task_name":"x","questions":{"u":{"type":"noul","instructions":"y?"}},"pictures":[{"mime_type":"application/pdf","data":"AQID"}]}`)
	if code != 400 || asked != 1 {
		t.Errorf("pdf: %d %v", code, out)
	}
}

// DM-53 The block's error is a 502 with its message
func TestDM53_TheBlocksErrorIsA502WithItsMessage(t *testing.T) {
	// Given jev whose server answers 401
	srv := evalServer(t, func(context.Context, string, decide.Request) (decide.Result, error) {
		return decide.Result{}, fmt.Errorf("decision of ha.evaluate failed (models jev): %w", &llm.Error{StatusCode: 401, Body: "User not found."})
	})
	// When POST /v1/evaluate asks it
	code, out := do(t, srv, "POST", "/v1/evaluate", "secret", threeHA)
	// Then the answer is 502 saying the key was refused, and the service logged it
	if code != 502 || out["error"] != "the decision model refuses Mira's key: decision of ha.evaluate failed (models jev): llm server returned 401: User not found." {
		t.Errorf("%d %v", code, out)
	}
}
