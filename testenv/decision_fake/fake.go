// Package decisionfake is a fake decision model for the tests of Mira's
// decision models (docs/spec/decision-models.md; docs/spec/fake-devices.md):
// a System One server as OpenRouter's, without a model, deterministic. It
// lists one decision model and answers every question by a fixed rule:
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

// Model is the one decision model the fake lists.
const Model = "fake/decider-1"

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
		write(w, http.StatusOK, map[string]any{"data": []any{map[string]any{
			"id": Model, "context_length": 32768,
			"pricing":      map[string]string{"prompt": "0.00000001", "completion": "0"},
			"architecture": map[string]any{"output_modalities": []string{"decisions"}},
		}}})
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
			json.Unmarshal(q.Criteria, &opts)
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
			json.Unmarshal(q.Criteria, &levels)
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
	json.NewEncoder(w).Encode(v)
}
