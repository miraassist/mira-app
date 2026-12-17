package llm

import (
	"bufio"
	"encoding/json"
	"fmt"
	"io"
	"net/url"
	"strings"

	"github.com/miraassist/mira-app/internal/config"
)

// The Responses API of ChatGPT's codex endpoint, which takes a subscription's
// sign-in (docs/spec/subscription-sign-in.md, Renewing and using): Mira's
// chat request goes there translated, and the streamed events come back as
// Mira's answer. The endpoint takes only streamed calls (C4) and keeps
// nothing (store false), so every request carries the whole conversation
// (C7).

// CodexEndpoint is the address a model with a subscription's sign-in has.
const CodexEndpoint = config.CodexEndpoint

// IsCodexEndpoint tells whether an endpoint is the codex endpoint.
func IsCodexEndpoint(endpoint string) bool {
	return strings.TrimRight(endpoint, "/") == CodexEndpoint
}

// codexHost is the host of CodexEndpoint.
func codexHost(baseURL string) bool {
	u, err := url.Parse(baseURL)
	return err == nil && u.Host == "chatgpt.com" && strings.HasPrefix(u.Path, "/backend-api/codex")
}

type responsesRequest struct {
	Model        string          `json:"model"`
	Instructions string          `json:"instructions,omitempty"`
	Input        []any           `json:"input"`
	Tools        []responsesTool `json:"tools,omitempty"`
	ToolChoice   any             `json:"tool_choice,omitempty"`
	Reasoning    map[string]any  `json:"reasoning,omitempty"`
	Text         map[string]any  `json:"text,omitempty"`
	Store        bool            `json:"store"`
	Stream       bool            `json:"stream"`
}

type responsesTool struct {
	Type        string          `json:"type"`
	Name        string          `json:"name"`
	Description string          `json:"description,omitempty"`
	Parameters  json.RawMessage `json:"parameters"`
	// Strict is false: Mira's schemas are not all of the strict form, and
	// the Responses API makes a tool strict when nothing is said.
	Strict bool `json:"strict"`
}

type inputText struct {
	Type string `json:"type"`
	Text string `json:"text"`
}

type inputMessage struct {
	Type    string      `json:"type"`
	Role    string      `json:"role"`
	Content []inputText `json:"content"`
}

type functionCall struct {
	Type      string `json:"type"`
	CallID    string `json:"call_id"`
	Name      string `json:"name"`
	Arguments string `json:"arguments"`
}

type functionCallOutput struct {
	Type   string `json:"type"`
	CallID string `json:"call_id"`
	Output string `json:"output"`
}

// toResponses translates a chat request. The leading system messages are
// the instructions; a system message later in the conversation goes as a
// developer message. temperature, max_tokens and llama.cpp's fields are not
// sent: the endpoint's models think and its limits are the subscription's.
func toResponses(req ChatRequest) responsesRequest {
	out := responsesRequest{Model: req.Model, Store: false, Stream: true, Input: []any{}}
	var instructions []string
	leading := true
	for _, m := range req.Messages {
		if m.Role == RoleSystem && leading {
			instructions = append(instructions, m.Content)
			continue
		}
		leading = false
		switch m.Role {
		case RoleSystem:
			out.Input = append(out.Input, inputMessage{"message", "developer", []inputText{{"input_text", m.Content}}})
		case RoleUser:
			out.Input = append(out.Input, inputMessage{"message", "user", []inputText{{"input_text", m.Content}}})
		case RoleAssistant:
			if m.Content != "" {
				out.Input = append(out.Input, inputMessage{"message", "assistant", []inputText{{"output_text", m.Content}}})
			}
			for _, tc := range m.ToolCalls {
				out.Input = append(out.Input, functionCall{"function_call", tc.ID, tc.Function.Name, tc.Function.Arguments})
			}
		case RoleTool:
			out.Input = append(out.Input, functionCallOutput{"function_call_output", m.ToolCallID, m.Content})
		}
	}
	out.Instructions = strings.Join(instructions, "\n\n")
	for _, t := range req.Tools {
		out.Tools = append(out.Tools, responsesTool{Type: "function", Name: t.Function.Name,
			Description: t.Function.Description, Parameters: t.Function.Parameters})
	}
	switch tc := req.ToolChoice.(type) {
	case string:
		if len(out.Tools) > 0 {
			out.ToolChoice = tc
		}
	case map[string]any:
		if f, ok := tc["function"].(map[string]any); ok {
			out.ToolChoice = map[string]any{"type": "function", "name": f["name"]}
		}
	}
	if req.ReasoningEffort != "" {
		out.Reasoning = map[string]any{"effort": req.ReasoningEffort}
	}
	if rf, ok := req.ResponseFormat.(map[string]any); ok {
		switch rf["type"] {
		case "json_schema":
			js, _ := rf["json_schema"].(map[string]any)
			format := map[string]any{"type": "json_schema", "name": "result", "schema": js["schema"], "strict": false}
			if n, ok := js["name"].(string); ok && n != "" {
				format["name"] = n
			}
			out.Text = map[string]any{"format": format}
		case "json_object":
			out.Text = map[string]any{"format": map[string]any{"type": "json_object"}}
		}
	}
	return out
}

// responsesEvent is one server-sent event of the Responses API; only the
// fields Mira reads.
type responsesEvent struct {
	Type  string `json:"type"`
	Delta string `json:"delta"`
	Item  *struct {
		Type      string `json:"type"`
		CallID    string `json:"call_id"`
		Name      string `json:"name"`
		Arguments string `json:"arguments"`
	} `json:"item"`
	Response *struct {
		ID                string          `json:"id"`
		Model             string          `json:"model"`
		Usage             *responsesUsage `json:"usage"`
		IncompleteDetails *struct {
			Reason string `json:"reason"`
		} `json:"incomplete_details"`
		Error json.RawMessage `json:"error"`
	} `json:"response"`
}

type responsesUsage struct {
	InputTokens        int `json:"input_tokens"`
	OutputTokens       int `json:"output_tokens"`
	TotalTokens        int `json:"total_tokens"`
	InputTokensDetails *struct {
		CachedTokens int `json:"cached_tokens"`
	} `json:"input_tokens_details"`
	OutputTokensDetails *struct {
		ReasoningTokens int `json:"reasoning_tokens"`
	} `json:"output_tokens_details"`
}

func (u responsesUsage) usage() Usage {
	out := Usage{PromptTokens: u.InputTokens, CompletionTokens: u.OutputTokens, TotalTokens: u.TotalTokens}
	if d := u.InputTokensDetails; d != nil {
		out.PromptTokensDetails = &struct {
			CachedTokens int `json:"cached_tokens"`
		}{d.CachedTokens}
	}
	if d := u.OutputTokensDetails; d != nil {
		out.CompletionTokensDetails = &struct {
			ReasoningTokens int `json:"reasoning_tokens"`
		}{d.ReasoningTokens}
	}
	return out
}

// readResponsesStream reads the Responses API's stream: text pieces to
// onText (nil: kept only), function calls as tool calls, the usage of
// response.completed. A stream without response.completed or
// response.incomplete ended early; response.failed and error are the
// server's failure.
func readResponsesStream(body io.Reader, onText func(string)) (*ChatResponse, error) {
	out := &ChatResponse{Choices: []Choice{{Message: Message{Role: RoleAssistant}}}}
	choice := &out.Choices[0]
	var content strings.Builder
	sc := bufio.NewScanner(body)
	sc.Buffer(make([]byte, 64*1024), 4<<20)
	ended := false
	for sc.Scan() && !ended {
		data, ok := strings.CutPrefix(sc.Text(), "data:")
		if !ok {
			continue
		}
		data = strings.TrimSpace(data)
		if data == "" || data == "[DONE]" {
			continue
		}
		var ev responsesEvent
		if err := json.Unmarshal([]byte(data), &ev); err != nil {
			return nil, &UnreadableError{What: "llm stream", Input: "event: " + truncate(data, 300), Err: err}
		}
		switch ev.Type {
		case "response.output_text.delta":
			content.WriteString(ev.Delta)
			if onText != nil && ev.Delta != "" {
				onText(ev.Delta)
			}
		case "response.output_item.done":
			if ev.Item != nil && ev.Item.Type == "function_call" {
				choice.Message.ToolCalls = append(choice.Message.ToolCalls, ToolCall{ID: ev.Item.CallID, Type: "function",
					Function: FunctionCall{Name: ev.Item.Name, Arguments: ev.Item.Arguments}})
			}
		case "response.completed", "response.incomplete":
			ended = true
			choice.FinishReason = "stop"
			if len(choice.Message.ToolCalls) > 0 {
				choice.FinishReason = "tool_calls"
			}
			if r := ev.Response; r != nil {
				out.ID, out.Model = r.ID, r.Model
				if r.Usage != nil {
					out.Usage = r.Usage.usage()
				}
				if ev.Type == "response.incomplete" {
					choice.FinishReason = "length"
					if d := r.IncompleteDetails; d != nil && d.Reason == "content_filter" {
						choice.FinishReason = "content_filter"
					}
				}
			}
		case "response.failed", "error":
			return nil, &Error{StatusCode: 500, Body: truncate(data, 1000)}
		}
	}
	if err := sc.Err(); err != nil {
		return nil, fmt.Errorf("read llm stream: %w", err)
	}
	if !ended {
		return nil, fmt.Errorf("llm stream ended early")
	}
	choice.Message.Content = content.String()
	return out, nil
}
