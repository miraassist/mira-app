package main

import (
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/miraassist/mira-app/internal/channels/haconv"
	"github.com/miraassist/mira-app/internal/config"
	"github.com/miraassist/mira-app/internal/hooks"
	"github.com/miraassist/mira-app/internal/i18n"
	"github.com/miraassist/mira-app/internal/llm"
	"github.com/miraassist/mira-app/internal/testsupport/fakellm"
	"github.com/miraassist/mira-app/internal/testsupport/logcap"
	"github.com/miraassist/mira-app/internal/tools"
)

// The service's scenarios of docs/spec/generation-tasks.feature (GT-01,
// GT-10 to GT-14): the app's generation run behind POST /v1/generate, the
// model "smart" a fake model server.

// generationApp is an app with the generation model smart on model, the
// decision model jev, and POST /v1/generate as the integration calls it.
func generationApp(t *testing.T, script ...fakellm.Step) (*app, *fakellm.Server, *logcap.Lines, http.Handler) {
	t.Helper()
	a, _, model := deliveryApp(t, script...)
	log, lines := logcap.Logger()
	a.log = log
	a.cfg.Models["smart"] = config.LLM{BaseURL: model.BaseURL(), Model: "smart-model", Privacy: config.PrivacyCloud,
		Parallel: 4, MaxToolRounds: 3, ContextTokens: 8192, CompactAtFraction: 0.9}
	a.cfg.Models["jev"] = config.LLM{Kind: config.KindDecision, BaseURL: "http://jev/v1", Model: "typesafe/jev-1.14",
		Privacy: config.PrivacyCloud}
	a.live = a.cfg
	a.models["smart"] = llm.New(llm.Options{BaseURL: model.BaseURL(), Model: "smart-model", Log: log})
	a.agents = a.newAgents(tools.NewRegistry(nil), tools.NewGuard(i18n.DE, a.cfg.Security, a.store, nil, hooks.Load("", i18n.DE, nil)))
	srv := haconv.New(haconv.Options{Generate: a.generate, Store: a.store, Logger: log})
	return a, model, lines, srv
}

func post(t *testing.T, h http.Handler, body string) (int, map[string]any) {
	t.Helper()
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, httptest.NewRequest(http.MethodPost, "/v1/generate", strings.NewReader(body)))
	var out map[string]any
	json.Unmarshal(rec.Body.Bytes(), &out)
	return rec.Code, out
}

// GT-01 The status names every model with its kind
func TestGT01_TheStatusNamesEveryModelWithItsKind(t *testing.T) {
	// Given mira.yaml has main, smart and the decision model jev
	a, _, _, _ := generationApp(t)
	// When the integration asks GET /v1/status
	srv := haconv.New(haconv.Options{AITaskModels: func() []haconv.StatusModel { return aiTaskModels(a.liveConfig()) },
		Store: a.store, Logger: a.log})
	rec := httptest.NewRecorder()
	srv.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/v1/status", nil))
	var status map[string]any
	json.Unmarshal(rec.Body.Bytes(), &status)
	// Then ai_task_models lists jev as decision, main and smart as generation, each with its model and privacy, sorted by name
	want := "[map[kind:decision model:typesafe/jev-1.14 name:jev privacy:cloud] map[kind:generation model:" +
		a.cfg.Models["main"].Model + " name:main privacy:" + a.cfg.Models["main"].Privacy + "] " +
		"map[kind:generation model:smart-model name:smart privacy:cloud]]"
	if got := fmt.Sprint(status["ai_task_models"]); got != want {
		t.Errorf("ai_task_models\n got %s\nwant %s", got, want)
	}
	// And decision_models is not sent
	if _, ok := status["decision_models"]; ok {
		t.Error("decision_models is sent")
	}
}

// GT-10 A task without a structure gives the model's text
func TestGT10_ATaskWithoutAStructureGivesTheModelsText(t *testing.T) {
	// Given the generation model smart
	_, model, _, srv := generationApp(t, fakellm.Step{Content: "Das Garagentor lüftet die Fahrräder."})
	// When POST /v1/generate asks smart with instructions and no structure
	code, out := post(t, srv, `{"model":"smart","task_name":"Garage","instructions":"Schreib eine witzige Nachricht zum Garagentor."}`)
	// Then one isolated run ha.generate without tools goes to smart with the fixed system message and the instructions
	if code != 200 || len(model.Requests()) != 1 {
		t.Fatalf("%d %v, requests %d", code, out, len(model.Requests()))
	}
	req := model.Last().Request
	if req.Model != "smart-model" || len(req.Tools) != 0 || req.ResponseFormat != nil || len(req.Messages) != 2 ||
		req.Messages[0].Role != llm.RoleSystem || !strings.HasPrefix(req.Messages[0].Content, "You do a task for Home Assistant.") ||
		!strings.Contains(req.Messages[1].Content, "Schreib eine witzige Nachricht zum Garagentor.") {
		t.Fatalf("request %+v", req)
	}
	// And the answer's data is the model's text
	if out["data"] != "Das Garagentor lüftet die Fahrräder." {
		t.Errorf("data %v", out["data"])
	}
}

// GT-11 A task with a structure gives the checked JSON
func TestGT11_ATaskWithAStructureGivesTheCheckedJSON(t *testing.T) {
	// Given the generation model smart answering {"title": "Tor offen"}
	_, model, _, srv := generationApp(t, fakellm.Step{Content: `{"title": "Tor offen"}`})
	// When POST /v1/generate asks smart with a structure that requires title
	code, out := post(t, srv, `{"model":"smart","task_name":"Garage","instructions":"Gib einen Titel.",`+
		`"structure":{"type":"object","properties":{"title":{"type":"string"}},"required":["title"]}}`)
	// Then the model's request carries the structure as its response format
	format, _ := json.Marshal(model.Last().Request.ResponseFormat)
	if !strings.Contains(string(format), `"title":{"type":"string"}`) || !strings.Contains(string(format), `"required":["title"]`) {
		t.Fatalf("response format %s", format)
	}
	// And the answer's data is {"title": "Tor offen"}
	if data, _ := out["data"].(map[string]any); code != 200 || data["title"] != "Tor offen" {
		t.Errorf("%d %v", code, out)
	}
}

// GT-12 What cannot be asked is refused
func TestGT12_WhatCannotBeAskedIsRefused(t *testing.T) {
	// Given the decision model jev
	_, model, _, srv := generationApp(t)
	// When POST /v1/generate names jev, names a model that does not exist, and sends empty instructions
	code1, out1 := post(t, srv, `{"model":"jev","task_name":"x","instructions":"y"}`)
	code2, out2 := post(t, srv, `{"model":"nichts","task_name":"x","instructions":"y"}`)
	code3, out3 := post(t, srv, `{"model":"smart","task_name":"x","instructions":"  "}`)
	// Then the first two are 404 naming the model, the third 400, and no model is asked
	if code1 != 404 || out1["error"] != `"jev" is not one of Mira's generation models` {
		t.Errorf("jev: %d %v", code1, out1)
	}
	if code2 != 404 || out2["error"] != `"nichts" is not one of Mira's generation models` {
		t.Errorf("unknown: %d %v", code2, out2)
	}
	if code3 != 400 || out3["error"] != "instructions are empty" {
		t.Errorf("empty: %d %v", code3, out3)
	}
	// A structure that is no object's schema is refused too.
	if code, out := post(t, srv, `{"model":"smart","task_name":"x","instructions":"y","structure":{"type":"string"}}`); code != 400 {
		t.Errorf("structure: %d %v", code, out)
	}
	if n := len(model.Requests()); n != 0 {
		t.Errorf("%d model requests", n)
	}
}

// GT-13 A failed model is a 502 with its cause first
func TestGT13_AFailedModelIsA502WithItsCauseFirst(t *testing.T) {
	// Given smart whose server refuses the key and that has no fallback
	_, _, lines, srv := generationApp(t, fakellm.Step{Status: 401, Body: `{"error":{"message":"invalid key"}}`})
	// When POST /v1/generate asks smart
	code, out := post(t, srv, `{"model":"smart","task_name":"Garage","instructions":"Schreib etwas."}`)
	// Then the answer is 502 beginning "the model refuses Mira's key", and the run's log line names smart
	if msg, _ := out["error"].(string); code != 502 || !strings.HasPrefix(msg, "the model refuses Mira's key: ") {
		t.Fatalf("%d %v", code, out)
	}
	if lines.Line("agent done", "agent=ha.generate", "model=smart", "status=failed") == "" {
		t.Errorf("no run line:\n%s", lines)
	}
}

// GT-14 An answer that does not follow the structure is a 502
func TestGT14_AnAnswerThatDoesNotFollowTheStructureIsA502(t *testing.T) {
	// Given smart answering text that is no JSON to a task with a structure
	_, _, _, srv := generationApp(t, fakellm.Step{Content: "Ein Titel wäre: Tor offen"})
	// When POST /v1/generate asks smart
	code, out := post(t, srv, `{"model":"smart","task_name":"Garage","instructions":"Gib einen Titel.",`+
		`"structure":{"type":"object","properties":{"title":{"type":"string"}},"required":["title"]}}`)
	// Then the answer is 502 beginning "the answer does not follow the structure", with the start of the answer
	msg, _ := out["error"].(string)
	if code != 502 || !strings.HasPrefix(msg, "the answer does not follow the structure: ") || !strings.Contains(msg, "Ein Titel wäre") {
		t.Fatalf("%d %v", code, out)
	}
}
