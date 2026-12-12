package haconv

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net"
	"net/http"
	"net/url"
	"strings"

	"github.com/miraassist/mira-app/internal/agent"
	"github.com/miraassist/mira-app/internal/llm"
)

// Home Assistant's generation tasks (docs/spec/generation-tasks.md):
// POST /v1/generate has one of Mira's generation models do the task.

// Generate has the generation model name do the task: the text, or with a
// schema the checked JSON (agent.ErrNotGeneration for a name that is none).
type Generate func(ctx context.Context, name, instructions string, schema json.RawMessage) (any, error)

// GenerateRequest is Home Assistant's data generation task for a model;
// Structure is a JSON schema, as the integration made it from Home
// Assistant's selectors.
type GenerateRequest struct {
	Model        string          `json:"model"`
	TaskName     string          `json:"task_name"`
	Instructions string          `json:"instructions"`
	Structure    json.RawMessage `json:"structure,omitempty"`
}

// GenerateResponse is the task's data: a text, or the structure's JSON.
type GenerateResponse struct {
	Data any `json:"data"`
}

// structureSchema is the structure as the run's output schema: nil for
// none, an error for one that is no JSON schema of an object.
func structureSchema(raw json.RawMessage) (json.RawMessage, error) {
	if s := strings.TrimSpace(string(raw)); s == "" || s == "null" {
		return nil, nil
	}
	var schema map[string]any
	if err := json.Unmarshal(raw, &schema); err != nil {
		return nil, fmt.Errorf("structure is no JSON schema: %w", err)
	}
	if schema["type"] != "object" {
		return nil, fmt.Errorf("structure must be the JSON schema of an object (type object), not %v", schema["type"])
	}
	return raw, nil
}

// generate serves ai_task.generate_data on one of Mira's generation models.
func (s *Server) generate(w http.ResponseWriter, r *http.Request) {
	var in GenerateRequest
	if err := decode(r, &in); err != nil {
		s.log.Warn("generate: the task does not read; refused", "error", err)
		writeError(w, http.StatusBadRequest, err.Error())
		return
	}
	schema, err := structureSchema(in.Structure)
	if err == nil && strings.TrimSpace(in.Instructions) == "" {
		err = errors.New("instructions are empty")
	}
	if err != nil {
		s.log.Warn("generate: the task cannot be asked; refused", "task", in.TaskName, "model", in.Model, "error", err)
		writeError(w, http.StatusBadRequest, err.Error())
		return
	}
	data, err := s.opts.Generate(r.Context(), in.Model, in.Instructions, schema)
	switch {
	case errors.Is(err, agent.ErrNotGeneration):
		s.log.Warn("generate: no such generation model; refused", "task", in.TaskName, "model", in.Model)
		writeError(w, http.StatusNotFound, fmt.Sprintf("%q is not one of Mira's generation models", in.Model))
		return
	case err != nil:
		// The run wrote its line; the cause comes first, as the user reads
		// it (docs/spec/models.md, When a model fails).
		writeError(w, http.StatusBadGateway, modelCause(err, "model")+err.Error())
		return
	}
	s.log.Info("generate answered", "task", in.TaskName, "model", in.Model, "structured", schema != nil)
	writeJSON(w, http.StatusOK, GenerateResponse{Data: data})
}

// modelCause is the start of a failed task's message, the cause as the
// user reads it (docs/spec/models.md, When a model fails); "" when the
// error names no such cause. noun is "model" or "decision model".
func modelCause(err error, noun string) string {
	var urlErr *url.Error
	var netErr net.Error
	switch {
	case errors.Is(err, agent.ErrOutput):
		return "the answer does not follow the structure: "
	case llm.Cause(err) == llm.CauseKey:
		return "the " + noun + " refuses Mira's key: "
	case llm.Cause(err) == llm.CauseUnreadable:
		return "the " + noun + " answers in a form Mira cannot read: "
	case errors.As(err, &urlErr), errors.As(err, &netErr), errors.Is(err, context.DeadlineExceeded):
		// Only a failure of the connection: llm.Cause counts every error
		// without an HTTP answer, a run's own too.
		return "Mira cannot reach the " + noun + ": "
	}
	return ""
}
