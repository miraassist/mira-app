package llm_test

import (
	"context"
	"encoding/json"
	"net/http"
	"net/url"
	"reflect"
	"strings"
	"testing"

	"github.com/miraassist/mira-app/internal/llm"
	"github.com/miraassist/mira-app/internal/testsupport/fakellm"
)

// toServer sends every request to the fake server, whatever host the
// client names: so a client for api.anthropic.com talks to the fake.
type toServer struct{ base *url.URL }

func (t toServer) RoundTrip(r *http.Request) (*http.Response, error) {
	r = r.Clone(r.Context())
	r.URL.Scheme, r.URL.Host, r.Host = t.base.Scheme, t.base.Host, t.base.Host
	r.URL.Path = "/v1/chat/completions"
	return http.DefaultTransport.RoundTrip(r)
}

// strictTestSchema has an object without additionalProperties, bounds the
// limits do not take, a nested object in an array, a property named like a
// keyword and an object whose keys are left open.
const strictTestSchema = `{"type":"object","properties":{
"importance":{"type":"integer","minimum":0,"maximum":3},
"minimum":{"type":"string","maxLength":40},
"items":{"type":"array","minItems":2,"items":{"type":"object","properties":{"kind":{"type":"string"}},"required":["kind"]}},
"fields":{"type":"object","additionalProperties":{"type":"string"}}},
"required":["importance"]}`

func askWithSchema(t *testing.T, endpoint string) map[string]any {
	t.Helper()
	var body struct {
		ResponseFormat struct {
			JSONSchema map[string]any `json:"json_schema"`
		} `json:"response_format"`
	}
	raw := sentWithSchema(t, endpoint, strictTestSchema)
	if err := json.Unmarshal(raw, &body); err != nil {
		t.Fatalf("request %s: %v", raw, err)
	}
	return body.ResponseFormat.JSONSchema
}

// sentWithSchema is the request's body as the server gets it.
func sentWithSchema(t *testing.T, endpoint, schema string) []byte {
	t.Helper()
	srv := fakellm.New(fakellm.Step{Content: `{"importance":1}`})
	defer srv.Close()
	base, _ := url.Parse(srv.Server.URL)
	c := llm.New(llm.Options{BaseURL: endpoint, Model: "claude-haiku-5-5",
		HTTPClient: &http.Client{Transport: toServer{base}}})
	rf := map[string]any{"type": "json_schema",
		"json_schema": map[string]any{"name": "result", "schema": json.RawMessage(schema)}}
	if _, err := c.Chat(context.Background(), llm.ChatRequest{
		Messages: []llm.Message{{Role: llm.RoleUser, Content: "Lies das"}}, ResponseFormat: rf}); err != nil {
		t.Fatal(err)
	}
	return srv.Last().RawBody
}

// SH-22 The schema reaches every server in its order
func TestSH22_TheSchemaReachesEveryServerInItsOrder(t *testing.T) {
	// Given a schema whose keys are not in alphabetical order, with a bound Anthropic does not take
	schema := `{"type":"object","properties":{"title":{"type":"string","maxLength":40},"answer":{"anyOf":[` +
		`{"type":"object","properties":{"kind":{"const":"a"},"fields":{"type":"string"}},"required":["kind","fields"]}]}},"required":["title","answer"]}`
	// When it is sent to Anthropic's own server and to another one
	for _, endpoint := range []string{"https://api.anthropic.com/v1", "https://openrouter.ai/api/v1"} {
		sent := string(sentWithSchema(t, endpoint, schema))
		// Then the request has its keys in the schema's order
		at := -1
		for _, k := range []string{`"title":{`, `"answer":{`, `"kind":{`, `"fields":{`} {
			i := strings.Index(sent, k)
			if i <= at {
				t.Errorf("%s: %s is missing or not in its place: %s", endpoint, k, sent)
			}
			at = i
		}
	}
}

// MO-70: Anthropic's own server gets a strict schema it takes
// (docs/spec/models.md, decision 12).
func TestMO70_AnthropicsOwnServerGetsAStrictSchemaItTakes(t *testing.T) {
	js := askWithSchema(t, "https://api.anthropic.com/v1")
	if js["strict"] != true {
		t.Errorf("strict = %v, want true", js["strict"])
	}
	var want any
	json.Unmarshal([]byte(`{"type":"object","additionalProperties":false,"properties":{
"importance":{"type":"integer"},
"minimum":{"type":"string"},
"items":{"type":"array","items":{"type":"object","additionalProperties":false,"properties":{"kind":{"type":"string"}},"required":["kind"]}},
"fields":{"type":"object","additionalProperties":{"type":"string"}}},
"required":["importance"]}`), &want)
	if !reflect.DeepEqual(js["schema"], want) {
		got, _ := json.Marshal(js["schema"])
		t.Errorf("schema sent:\n%s", got)
	}
}

// MO-71: every other server gets the schema unchanged.
func TestMO71_EveryOtherServerGetsTheSchemaUnchanged(t *testing.T) {
	js := askWithSchema(t, "https://openrouter.ai/api/v1")
	if _, has := js["strict"]; has {
		t.Errorf("strict sent to another server: %v", js["strict"])
	}
	var want any
	json.Unmarshal([]byte(strictTestSchema), &want)
	if !reflect.DeepEqual(js["schema"], want) {
		got, _ := json.Marshal(js["schema"])
		t.Errorf("schema changed:\n%s", got)
	}
}

// MO-72: reasoning_effort none switches a Claude model's thinking off on
// Anthropic's own server; another value goes as it is; another server gets
// reasoning_effort unchanged (docs/spec/models.md, decision 13).
func TestMO72_ReasoningEffortNoneSwitchesThinkingOffOnAnthropic(t *testing.T) {
	ask := func(endpoint, effort string) map[string]any {
		t.Helper()
		srv := fakellm.New(fakellm.Step{Content: "ok"})
		defer srv.Close()
		base, _ := url.Parse(srv.Server.URL)
		c := llm.New(llm.Options{BaseURL: endpoint, Model: "claude-haiku-5-5", HTTPClient: &http.Client{Transport: toServer{base}}})
		if _, err := c.Chat(context.Background(), llm.ChatRequest{
			Messages: []llm.Message{{Role: llm.RoleUser, Content: "Hallo"}}, ReasoningEffort: effort}); err != nil {
			t.Fatal(err)
		}
		var body map[string]any
		json.Unmarshal(srv.Last().RawBody, &body)
		return body
	}
	b := ask("https://api.anthropic.com/v1", "none")
	if !reflect.DeepEqual(b["thinking"], map[string]any{"type": "disabled"}) || b["reasoning_effort"] != nil {
		t.Errorf("none at Anthropic: thinking %v, reasoning_effort %v", b["thinking"], b["reasoning_effort"])
	}
	b = ask("https://api.anthropic.com/v1", "low")
	if b["thinking"] != nil || b["reasoning_effort"] != "low" {
		t.Errorf("low at Anthropic: thinking %v, reasoning_effort %v", b["thinking"], b["reasoning_effort"])
	}
	b = ask("https://openrouter.ai/api/v1", "none")
	if b["thinking"] != nil || b["reasoning_effort"] != "none" {
		t.Errorf("none elsewhere: thinking %v, reasoning_effort %v", b["thinking"], b["reasoning_effort"])
	}
}
