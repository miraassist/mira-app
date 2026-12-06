package tools

import (
	"context"
	"encoding/json"
	"strings"
	"testing"
)

// SH-04 A wrong tool argument goes back to the model
func TestSH04_AWrongToolArgumentGoesBackToTheModel(t *testing.T) {
	// Given a tool whose schema names the key fields with additionalProperties false
	ran := 0
	r := NewRegistry(nil, InternalTool{Name: "fill",
		Schema: `{"type":"object","additionalProperties":false,"properties":{"fields":{"type":"object"}},"required":["fields"]}`,
		Run:    func(context.Context, Invocation) (string, error) { ran++; return "ok", nil }})
	// When the model calls it with an unknown key
	text, isErr, err := r.Execute(context.Background(), Invocation{Name: "fill", Args: json.RawMessage(`{"fields":{},"felder":{}}`)})
	// Then the tool does not run and its result names the key and the keys allowed
	if err != nil || !isErr || ran != 0 || !strings.Contains(text, `"felder"`) || !strings.Contains(text, "allowed: fields") {
		t.Errorf("text %q, isErr %v, err %v, ran %d", text, isErr, err, ran)
	}
	// A call that follows runs; no arguments count as {}.
	if text, isErr, _ := r.Execute(context.Background(), Invocation{Name: "fill", Args: json.RawMessage(`{"fields":{"a":"b"}}`)}); isErr || ran != 1 {
		t.Errorf("good call: %q %v", text, isErr)
	}
	r2 := NewRegistry(nil, InternalTool{Name: "none", Schema: `{"type":"object","properties":{}}`,
		Run: func(context.Context, Invocation) (string, error) { return "ok", nil }})
	if text, isErr, _ := r2.Execute(context.Background(), Invocation{Name: "none"}); isErr {
		t.Errorf("no arguments: %q", text)
	}
}
