package llm_test

import (
	"context"
	"encoding/json"
	"io"
	"net/http"
	"strings"
	"testing"

	"github.com/miraassist/mira-app/internal/llm"
	"github.com/miraassist/mira-app/internal/testsupport/fakecodex"
)

// codexClient is a client for the codex endpoint, signed in with a token of
// the fake.
func codexClient(t *testing.T, steps ...fakecodex.Step) (*llm.Client, *fakecodex.Server) {
	t.Helper()
	fake := fakecodex.New(steps...)
	t.Cleanup(fake.Close)
	access, _, _ := fake.Tokens()
	c := llm.New(llm.Options{BaseURL: llm.CodexEndpoint, Model: "gpt-6.3-astra", APIKey: access,
		HTTPClient: &http.Client{Transport: fake.Transport()}})
	return c, fake
}

var lightTool = llm.Tool{Type: "function", Function: llm.ToolFunction{Name: "licht_schalten", Description: "Schaltet ein Licht.",
	Parameters: json.RawMessage(`{"type":"object","properties":{"raum":{"type":"string"}}}`)}}

// SG-03: a chat request goes to the codex endpoint as a Responses request.
func TestSG03_AChatRequestGoesAsAResponsesRequest(t *testing.T) {
	c, fake := codexClient(t, fakecodex.Step{Text: []string{"ok"}})
	temp := 0.3
	_, err := c.Chat(context.Background(), llm.ChatRequest{
		Messages: []llm.Message{
			{Role: llm.RoleSystem, Content: "Du bist Mira."},
			{Role: llm.RoleSystem, Content: "Es ist Abend."},
			{Role: llm.RoleUser, Content: "Mach Licht."},
			{Role: llm.RoleSystem, Content: "Später gesagt."},
		},
		Tools: []llm.Tool{lightTool}, ToolChoice: "auto", Temperature: &temp, MaxTokens: 500, ReasoningEffort: "low",
	})
	if err != nil {
		t.Fatal(err)
	}
	reqs := fake.Requests()
	if len(reqs) != 1 || reqs[0].Path != "/backend-api/codex/responses" {
		t.Fatalf("requests: %+v", reqs)
	}
	var got map[string]any
	if err := json.Unmarshal(reqs[0].Body, &got); err != nil {
		t.Fatal(err)
	}
	if got["instructions"] != "Du bist Mira.\n\nEs ist Abend." || got["store"] != false || got["stream"] != true ||
		got["model"] != "gpt-6.3-astra" || got["tool_choice"] != "auto" {
		t.Errorf("request: %s", reqs[0].Body)
	}
	for _, k := range []string{"temperature", "max_tokens", "max_output_tokens", "messages"} {
		if _, ok := got[k]; ok {
			t.Errorf("%s sent: %s", k, reqs[0].Body)
		}
	}
	if r, _ := got["reasoning"].(map[string]any); r["effort"] != "low" {
		t.Errorf("reasoning: %v", got["reasoning"])
	}
	input, _ := json.Marshal(got["input"])
	want := `[{"content":[{"text":"Mach Licht.","type":"input_text"}],"role":"user","type":"message"},` +
		`{"content":[{"text":"Später gesagt.","type":"input_text"}],"role":"developer","type":"message"}]`
	if string(input) != want {
		t.Errorf("input: %s", input)
	}
	tools, _ := json.Marshal(got["tools"])
	if !strings.Contains(string(tools), `"name":"licht_schalten"`) || !strings.Contains(string(tools), `"strict":false`) ||
		!strings.Contains(string(tools), `"type":"function"`) {
		t.Errorf("tools: %s", tools)
	}
}

// SG-04: streamed text and tool calls come back as Mira's answer.
func TestSG04_StreamedTextAndToolCallsComeBack(t *testing.T) {
	c, _ := codexClient(t, fakecodex.Step{Text: []string{"Ich ", "schalte."}, Calls: []fakecodex.Call{{Name: "licht_schalten", Arguments: `{"raum":"Küche"}`}}})
	var pieces []string
	resp, err := c.ChatStream(context.Background(), llm.ChatRequest{Messages: []llm.Message{{Role: llm.RoleUser, Content: "Licht"}},
		Tools: []llm.Tool{lightTool}}, func(s string) { pieces = append(pieces, s) })
	if err != nil {
		t.Fatal(err)
	}
	m := resp.Message()
	if strings.Join(pieces, "|") != "Ich |schalte." || m.Content != "Ich schalte." {
		t.Errorf("text: %q %q", pieces, m.Content)
	}
	if len(m.ToolCalls) != 1 || m.ToolCalls[0].ID != "call_1" || m.ToolCalls[0].Function.Name != "licht_schalten" ||
		m.ToolCalls[0].Function.Arguments != `{"raum":"Küche"}` || resp.FinishReason() != "tool_calls" {
		t.Errorf("calls: %+v %s", m.ToolCalls, resp.FinishReason())
	}
	if resp.Usage.PromptTokens != 120 || resp.Usage.CompletionTokens != 7 || resp.CachedTokens() != 100 || resp.Usage.ThinkingTokens() != 3 {
		t.Errorf("usage: %+v", resp.Usage)
	}
	// Chat without streaming reads the same stream, the endpoint takes no other.
	c2, _ := codexClient(t, fakecodex.Step{Text: []string{"ok"}, Incomplete: true})
	resp, err = c2.Chat(context.Background(), llm.ChatRequest{Messages: []llm.Message{{Role: llm.RoleUser, Content: "x"}}})
	if err != nil || resp.Message().Content != "ok" || resp.FinishReason() != "length" {
		t.Errorf("chat: %+v %v", resp, err)
	}
}

// SG-05: a tool result goes back as function_call_output with the call's id,
// after the call itself.
func TestSG05_AToolResultGoesBackAsFunctionCallOutput(t *testing.T) {
	c, fake := codexClient(t, fakecodex.Step{Text: []string{"Ist an."}})
	_, err := c.Chat(context.Background(), llm.ChatRequest{Messages: []llm.Message{
		{Role: llm.RoleUser, Content: "Licht"},
		{Role: llm.RoleAssistant, ToolCalls: []llm.ToolCall{{ID: "call_9", Type: "function",
			Function: llm.FunctionCall{Name: "licht_schalten", Arguments: `{"raum":"Küche"}`}}}},
		{Role: llm.RoleTool, ToolCallID: "call_9", Content: `{"ok":true}`},
	}, Tools: []llm.Tool{lightTool}})
	if err != nil {
		t.Fatal(err)
	}
	var got struct {
		Input []map[string]any `json:"input"`
	}
	json.Unmarshal(fake.Requests()[0].Body, &got)
	if len(got.Input) != 3 || got.Input[1]["type"] != "function_call" || got.Input[1]["call_id"] != "call_9" ||
		got.Input[1]["name"] != "licht_schalten" || got.Input[2]["type"] != "function_call_output" ||
		got.Input[2]["call_id"] != "call_9" || got.Input[2]["output"] != `{"ok":true}` {
		t.Errorf("input: %v", got.Input)
	}
}

// A stream that ends without response.completed is no answer, and one with
// response.failed is the server's failure.
func TestACodexStreamWithoutItsEndIsNoAnswer(t *testing.T) {
	for name, body := range map[string]string{
		"early":  "data: {\"type\":\"response.created\"}\n\ndata: {\"type\":\"response.output_text.delta\",\"delta\":\"o\"}\n\n",
		"failed": "data: {\"type\":\"response.failed\",\"response\":{\"error\":{\"message\":\"boom\"}}}\n\n",
	} {
		tr := streamOnce(body)
		c := llm.New(llm.Options{BaseURL: llm.CodexEndpoint, Model: "m", APIKey: "k", MaxRetries: 0, HTTPClient: &http.Client{Transport: tr}})
		if _, err := c.Chat(context.Background(), llm.ChatRequest{Messages: []llm.Message{{Role: llm.RoleUser, Content: "x"}}}); err == nil {
			t.Errorf("%s: no error", name)
		}
	}
}

type streamOnce string

func (s streamOnce) RoundTrip(r *http.Request) (*http.Response, error) {
	return &http.Response{StatusCode: http.StatusOK, Header: http.Header{"Content-Type": {"text/event-stream"}},
		Body: ioNopCloser(string(s)), Request: r}, nil
}

func ioNopCloser(s string) io.ReadCloser { return io.NopCloser(strings.NewReader(s)) }
