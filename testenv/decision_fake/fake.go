// Package decisionfake is a fake model server for the tests of Mira's
// decision and generation models (docs/spec/decision-models.md,
// docs/spec/generation-tasks.md; docs/spec/fake-devices.md): OpenRouter's
// paths, without a model, deterministic. It lists a decision model and a
// generation model (GET /api/v1/models; with output_modalities=decisions
// only the decision model).
//
// The generation model (POST /api/v1/chat/completions) answers "Aufgabe: "
// and the last user message; with a json_schema response format, an object
// that fills each property by its type: a string "fake", a number 1, a
// boolean true, an array [], an object {}.
//
// The decision model (POST /api/v1/systemone) answers every question by a
// fixed rule:
//
//   - noul: 0.9 when the state, as text, contains "yes" or "ja", else 0.1;
//   - choice: the first option by name, probability 1;
//   - score: the highest level, probability 1.
//
// A key "refused" is refused as OpenRouter refuses it (401). What it received
// is kept: GET /fake/received gives the request bodies, POST /fake/reset
// forgets them. The Go tests start it in the process; the test environment
// runs it as the container mira-test-decision (testenv/compose.yaml).
package decisionfake

import (
	"encoding/json"
	"io"
	"maps"
	"net/http"
	"slices"
	"strconv"
	"strings"
	"sync"
)

// Model is the decision model the fake lists; Writer its generation model.
const (
	Model  = "fake/decider-1"
	Writer = "fake/writer-1"
)

// RefusedKey is the key the fake refuses.
const RefusedKey = "refused"

// Fake is the server.
type Fake struct {
	mu       sync.Mutex
	received []json.RawMessage
}

// New is a fake with nothing received.
func New() *Fake { return &Fake{} }

// Received are the System One request bodies since the last reset.
func (f *Fake) Received() []json.RawMessage {
	f.mu.Lock()
	defer f.mu.Unlock()
	return slices.Clone(f.received)
}

func (f *Fake) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	switch {
	case r.Method == http.MethodGet && r.URL.Path == "/api/v1/models":
		models := []any{map[string]any{
			"id": Model, "context_length": 32768,
			"pricing":      map[string]string{"prompt": "0.00000001", "completion": "0"},
			"architecture": map[string]any{"output_modalities": []string{"decisions"}},
		}}
		if r.URL.Query().Get("output_modalities") != "decisions" {
			models = append(models, map[string]any{"id": Writer, "context_length": 32768,
				"pricing":      map[string]string{"prompt": "0", "completion": "0"},
				"architecture": map[string]any{"output_modalities": []string{"text"}}})
		}
		write(w, http.StatusOK, map[string]any{"data": models})
	case r.Method == http.MethodPost && r.URL.Path == "/api/v1/chat/completions":
		f.chat(w, r)
	case r.Method == http.MethodPost && r.URL.Path == "/api/v1/systemone":
		f.systemOne(w, r)
	case r.Method == http.MethodGet && r.URL.Path == "/fake/received":
		write(w, http.StatusOK, f.Received())
	case r.Method == http.MethodPost && r.URL.Path == "/fake/reset":
		f.mu.Lock()
		f.received = nil
		f.mu.Unlock()
		write(w, http.StatusOK, map[string]bool{"ok": true})
	default:
		http.NotFound(w, r)
	}
}

type question struct {
	Type     string          `json:"type"`
	Criteria json.RawMessage `json:"criteria"`
}

func (f *Fake) systemOne(w http.ResponseWriter, r *http.Request) {
	if key := strings.TrimPrefix(r.Header.Get("Authorization"), "Bearer "); key == "" || key == RefusedKey {
		write(w, http.StatusUnauthorized, map[string]any{"error": map[string]any{"message": "User not found.", "code": 401}})
		return
	}
	raw, _ := io.ReadAll(io.LimitReader(r.Body, 32<<20))
	var req struct {
		Model     string              `json:"model"`
		State     json.RawMessage     `json:"state"`
		Questions map[string]question `json:"questions"`
	}
	if err := json.Unmarshal(raw, &req); err != nil || req.Model != Model {
		write(w, http.StatusBadRequest, map[string]any{"error": map[string]any{"message": "Model " + req.Model + " does not exist", "code": 400}})
		return
	}
	f.mu.Lock()
	f.received = append(f.received, json.RawMessage(raw))
	f.mu.Unlock()
	state := strings.ToLower(string(req.State))
	answers := map[string]any{}
	for name, q := range req.Questions {
		switch q.Type {
		case "noul":
			p := 0.1
			if strings.Contains(state, "yes") || strings.Contains(state, "ja") {
				p = 0.9
			}
			answers[name] = map[string]any{"type": "noul", "noul": p}
		case "choice":
			var opts map[string]string
			if err := json.Unmarshal(q.Criteria, &opts); err != nil {
				refuse(w, name, err)
				return
			}
			names := slices.Sorted(maps.Keys(opts))
			probs := map[string]float64{}
			for _, o := range names {
				probs[o] = 0
			}
			if len(names) > 0 {
				probs[names[0]] = 1
				answers[name] = map[string]any{"type": "choice", "choice": names[0], "probabilities": probs, "confidence": 1}
			}
		case "score":
			var levels []string
			if err := json.Unmarshal(q.Criteria, &levels); err != nil {
				refuse(w, name, err)
				return
			}
			probs := map[string]float64{}
			for i := range levels {
				probs[strconv.Itoa(i)] = 0
			}
			if len(levels) > 0 {
				probs[strconv.Itoa(len(levels)-1)] = 1
				answers[name] = map[string]any{"type": "score", "score": float64(len(levels) - 1), "probabilities": probs, "confidence": 1}
			}
		default:
			write(w, http.StatusBadRequest, map[string]any{"error": map[string]any{"message": "Invalid discriminator value at questions." + name + ".type", "code": 400}})
			return
		}
	}
	write(w, http.StatusOK, map[string]any{"model": Model + "-20261212", "answers": answers,
		"usage": map[string]any{"input_tokens": len(raw) / 4, "output_tokens": 20, "cost": 0}, "provider": "Fake"})
}

func write(w http.ResponseWriter, code int, v any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(code)
	// A write that fails has a client that left; nothing to tell it.
	_ = json.NewEncoder(w).Encode(v)
}

// refuse is a 400 for a question whose criteria do not read, as
// OpenRouter's validation answers.
func refuse(w http.ResponseWriter, name string, err error) {
	write(w, http.StatusBadRequest, map[string]any{"error": map[string]any{
		"message": "Invalid criteria at questions." + name + ".criteria: " + err.Error(), "code": 400}})
}

// chat answers a chat completion of the generation model.
func (f *Fake) chat(w http.ResponseWriter, r *http.Request) {
	if key := strings.TrimPrefix(r.Header.Get("Authorization"), "Bearer "); key == "" || key == RefusedKey {
		write(w, http.StatusUnauthorized, map[string]any{"error": map[string]any{"message": "User not found.", "code": 401}})
		return
	}
	raw, _ := io.ReadAll(io.LimitReader(r.Body, 32<<20))
	var req struct {
		Model    string `json:"model"`
		Messages []struct {
			Role    string `json:"role"`
			Content string `json:"content"`
		} `json:"messages"`
		ResponseFormat *struct {
			Type       string `json:"type"`
			JSONSchema struct {
				Schema map[string]any `json:"schema"`
			} `json:"json_schema"`
		} `json:"response_format"`
	}
	if err := json.Unmarshal(raw, &req); err != nil || req.Model != Writer {
		write(w, http.StatusBadRequest, map[string]any{"error": map[string]any{"message": "Model " + req.Model + " does not exist", "code": 400}})
		return
	}
	f.mu.Lock()
	f.received = append(f.received, json.RawMessage(raw))
	f.mu.Unlock()
	last := ""
	for _, m := range req.Messages {
		if m.Role == "user" {
			last = m.Content
		}
	}
	content := "Aufgabe: " + last
	if req.ResponseFormat != nil && req.ResponseFormat.Type == "json_schema" {
		out, _ := json.Marshal(fill(req.ResponseFormat.JSONSchema.Schema))
		content = string(out)
	}
	write(w, http.StatusOK, map[string]any{"id": "fake-chat", "model": Writer, "choices": []any{map[string]any{
		"index": 0, "message": map[string]any{"role": "assistant", "content": content}, "finish_reason": "stop"}},
		"usage": map[string]int{"prompt_tokens": len(raw) / 4, "completion_tokens": len(content) / 4}})
}

// fill is a value of the schema: an object with each property filled by its
// type.
func fill(schema map[string]any) any {
	switch schema["type"] {
	case "object":
		out := map[string]any{}
		props, _ := schema["properties"].(map[string]any)
		for name, p := range props {
			sub, _ := p.(map[string]any)
			out[name] = fill(sub)
		}
		return out
	case "string":
		return "fake"
	case "integer", "number":
		return 1
	case "boolean":
		return true
	case "array":
		return []any{}
	}
	return map[string]any{}
}
