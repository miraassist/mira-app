package haconv

import (
	"context"
	"encoding/base64"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"strings"

	"github.com/miraassist/mira-app/internal/agent"
	"github.com/miraassist/mira-app/internal/decide"
	"github.com/miraassist/mira-app/internal/llm"
)

// Home Assistant's decision tasks (docs/spec/decision-models.md, Mira's
// decision models in Home Assistant): the status names the decision
// models, POST /v1/evaluate asks one in Home Assistant's form.

// StatusDecisionModel is a decision model the integration offers as an
// ai_task entity.
type StatusDecisionModel struct {
	Name    string `json:"name"`
	Model   string `json:"model"`
	Privacy string `json:"privacy"`
}

// Evaluate asks the decision model name (agent.ErrNotDecision for a name
// that is none).
type Evaluate func(ctx context.Context, name string, req decide.Request) (decide.Result, error)

// maxEvaluateBody bounds a task with its pictures: OpenRouter takes 32 MiB
// a request.
const maxEvaluateBody = 32 << 20

// EvaluateRequest is Home Assistant's evaluation task for a model.
type EvaluateRequest struct {
	Model    string                  `json:"model"`
	TaskName string                  `json:"task_name"`
	State    json.RawMessage         `json:"state,omitempty"`
	Question map[string]EvalQuestion `json:"questions"`
	Pictures []EvalPicture           `json:"pictures,omitempty"`
}

// EvalQuestion is one of Home Assistant's questions: noul, choice
// (criteria a map of options) or score (criteria a list of levels).
type EvalQuestion struct {
	Type         string          `json:"type"`
	Instructions string          `json:"instructions"`
	Criteria     json.RawMessage `json:"criteria,omitempty"`
}

// EvalPicture is a picture of the task, its bytes in base64.
type EvalPicture struct {
	MIMEType string `json:"mime_type"`
	Data     string `json:"data"`
}

// EvalAnswer is one answer in Home Assistant's form.
type EvalAnswer struct {
	Type          string   `json:"type"`
	Noul          *float64 `json:"noul,omitempty"`
	Choice        string   `json:"choice,omitempty"`
	Score         *float64 `json:"score,omitempty"`
	Probabilities any      `json:"probabilities,omitempty"`
}

// EvaluateResponse is the task's answers by question.
type EvaluateResponse struct {
	Answers map[string]EvalAnswer `json:"answers"`
}

// decisionRequest reads Home Assistant's task as Mira's decision.
func decisionRequest(in EvaluateRequest) (decide.Request, error) {
	req := decide.Request{Questions: map[string]decide.Question{}}
	if st := strings.TrimSpace(string(in.State)); st != "" && st != "null" {
		var text string
		if json.Unmarshal(in.State, &text) == nil {
			req.State = text
		} else {
			var v any
			if err := json.Unmarshal(in.State, &v); err != nil {
				return req, fmt.Errorf("state: %w", err)
			}
			req.State = v
		}
	}
	for name, q := range in.Question {
		dq := decide.Question{Kind: decide.Kind(q.Type), Instructions: q.Instructions}
		switch dq.Kind {
		case decide.Choice:
			if err := json.Unmarshal(q.Criteria, &dq.Options); err != nil {
				return req, fmt.Errorf("question %q: criteria of a choice must be a map of options", name)
			}
		case decide.Score:
			if err := json.Unmarshal(q.Criteria, &dq.Levels); err != nil {
				return req, fmt.Errorf("question %q: criteria of a score must be a list of levels", name)
			}
		}
		req.Questions[name] = dq
	}
	for i, p := range in.Pictures {
		data, err := base64.StdEncoding.DecodeString(p.Data)
		if err != nil {
			return req, fmt.Errorf("picture %d: not base64: %w", i+1, err)
		}
		req.Pictures = append(req.Pictures, decide.Picture{MIME: p.MIMEType, Data: data})
	}
	return req, decide.Check(req)
}

// haAnswers writes Mira's answers in Home Assistant's form.
func haAnswers(res decide.Result) EvaluateResponse {
	out := EvaluateResponse{Answers: map[string]EvalAnswer{}}
	for name, a := range res.Answers {
		e := EvalAnswer{Type: string(a.Kind)}
		switch a.Kind {
		case decide.YesNo:
			yes := a.Yes
			e.Noul = &yes
		case decide.Choice:
			e.Choice, e.Probabilities = a.Choice, a.Options
		case decide.Score:
			score := a.Score
			e.Score, e.Probabilities = &score, a.Levels
		}
		out.Answers[name] = e
	}
	return out
}

// evaluate serves ai_task.evaluate on one of Mira's decision models.
func (s *Server) evaluate(w http.ResponseWriter, r *http.Request) {
	var in EvaluateRequest
	dec := json.NewDecoder(http.MaxBytesReader(w, r.Body, maxEvaluateBody))
	if err := dec.Decode(&in); err != nil {
		s.log.Warn("evaluate: the task does not read; refused", "error", err)
		writeError(w, http.StatusBadRequest, "invalid JSON body: "+err.Error())
		return
	}
	req, err := decisionRequest(in)
	if err != nil {
		s.log.Warn("evaluate: the task cannot be asked; refused", "task", in.TaskName, "model", in.Model, "error", err)
		writeError(w, http.StatusBadRequest, err.Error())
		return
	}
	res, err := s.opts.Evaluate(r.Context(), in.Model, req)
	switch {
	case errors.Is(err, agent.ErrNotDecision):
		s.log.Warn("evaluate: no such decision model; refused", "task", in.TaskName, "model", in.Model)
		writeError(w, http.StatusNotFound, fmt.Sprintf("%q is not one of Mira's decision models", in.Model))
		return
	case err != nil:
		// The runtime wrote its line with the models tried; the cause
		// comes first, as the user reads it (docs/spec/models.md, When a
		// model fails).
		msg := err.Error()
		switch llm.Cause(err) {
		case llm.CauseKey:
			msg = "the decision model refuses Mira's key: " + msg
		case llm.CauseUnreachable:
			msg = "Mira cannot reach the decision model: " + msg
		case llm.CauseUnreadable:
			msg = "the decision model answers in a form Mira cannot read: " + msg
		}
		writeError(w, http.StatusBadGateway, msg)
		return
	}
	attrs := []any{"task", in.TaskName, "model", in.Model, "answered_by", res.Model, "input_tokens", res.InputTokens}
	if res.Cost != nil {
		attrs = append(attrs, "cost_usd", *res.Cost)
	}
	s.log.Info("evaluate answered", attrs...)
	writeJSON(w, http.StatusOK, haAnswers(res))
}
