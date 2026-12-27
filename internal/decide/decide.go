// Package decide is the building block that asks a decision: typed
// questions on a state, answered with probabilities
// (docs/spec/decision-models.md, The building block). It writes the
// request and reads the answer, of a decision model (System One) and of a
// generation model (a structured answer); asking the model is the agent
// runtime's (agent.Runtime.Decide).
package decide

import (
	"encoding/base64"
	"encoding/json"
	"errors"
	"fmt"
	"maps"
	"slices"
	"strconv"
	"strings"

	"github.com/miraassist/mira-app/internal/llm"
)

// Kind is a question's type, as System One names it.
type Kind string

const (
	// YesNo asks whether a condition holds: the probability of yes.
	YesNo Kind = "noul"
	// Choice picks among named options: a probability each.
	Choice Kind = "choice"
	// Score assesses ordered levels: a probability each.
	Score Kind = "score"
)

// Question is one typed question.
type Question struct {
	Kind         Kind
	Instructions string
	// True and False say what yes and no mean (YesNo, optional).
	True, False string
	// Options are the named options of a Choice: name → what it means.
	Options map[string]string
	// Levels are a Score's levels, lowest first.
	Levels []string
}

// Picture is a picture the state carries (decision 14).
type Picture struct {
	MIME string
	Data []byte
}

// PictureTypes are the pictures a state may carry.
var PictureTypes = []string{"image/png", "image/jpeg", "image/webp"}

// Request is what a decision asks.
type Request struct {
	// State is a text, or a value sent as JSON; nil for none.
	State     any
	Pictures  []Picture
	Questions map[string]Question
}

// Answer is the answer to one question.
type Answer struct {
	Kind Kind
	// Yes is a YesNo's probability of yes.
	Yes float64
	// Choice is the option a Choice picked; Options its probabilities.
	Choice  string
	Options map[string]float64
	// Score is a Score's expected level (0 to levels-1); Levels the
	// probability of each.
	Score  float64
	Levels []float64
	// Confidence is the model's, when it gives one.
	Confidence *float64
}

// Result is a decision's answers, and what it cost.
type Result struct {
	Answers map[string]Answer
	// Model is the model that answered, as its server names it.
	Model string
	// InputTokens and OutputTokens are what its server names; NoUsage: it
	// named none (docs/spec/model-usage.md).
	InputTokens, OutputTokens int
	NoUsage                   bool
	// Cost is in USD when the server names it.
	Cost *float64
	// Generated: a generation model answered (decision 7).
	Generated bool
}

// Check says what of a request cannot be asked, naming the question.
func Check(req Request) error {
	if len(req.Questions) == 0 {
		return errors.New("a decision needs at least one question")
	}
	for _, name := range slices.Sorted(maps.Keys(req.Questions)) {
		q := req.Questions[name]
		switch {
		case strings.TrimSpace(name) == "":
			return errors.New("a question needs a name")
		case strings.TrimSpace(q.Instructions) == "":
			return fmt.Errorf("question %q has no instructions", name)
		}
		switch q.Kind {
		case YesNo:
		case Choice:
			if len(q.Options) < 2 {
				return fmt.Errorf("question %q: a choice needs at least two options", name)
			}
		case Score:
			if len(q.Levels) < 2 {
				return fmt.Errorf("question %q: a score needs at least two levels", name)
			}
		default:
			return fmt.Errorf("question %q has the type %q; the types are noul, choice and score", name, q.Kind)
		}
	}
	for _, p := range req.Pictures {
		if !slices.Contains(PictureTypes, p.MIME) {
			return fmt.Errorf("an attachment of type %q: a decision takes pictures only (%s)", p.MIME, strings.Join(PictureTypes, ", "))
		}
	}
	return nil
}

// StateStart is the start of a state, for an error or a log line.
func StateStart(state any) string {
	var s string
	switch v := state.(type) {
	case nil:
		return ""
	case string:
		s = v
	default:
		raw, _ := json.Marshal(v)
		s = string(raw)
	}
	return cut(s, 120)
}

func cut(s string, n int) string {
	if len(s) <= n {
		return s
	}
	return s[:n] + "…"
}

// stateText is the state as text, for a generation model or beside
// pictures.
func stateText(state any) string {
	switch v := state.(type) {
	case nil:
		return ""
	case string:
		return v
	default:
		raw, _ := json.Marshal(v)
		return string(raw)
	}
}

// SystemOneBody is the System One request for model.
func SystemOneBody(model string, req Request) ([]byte, error) {
	questions := map[string]any{}
	for name, q := range req.Questions {
		item := map[string]any{"type": q.Kind, "instructions": q.Instructions}
		switch q.Kind {
		case YesNo:
			if q.True != "" || q.False != "" {
				item["criteria"] = map[string]string{"true": q.True, "false": q.False}
			}
		case Choice:
			item["criteria"] = q.Options
		case Score:
			item["criteria"] = q.Levels
		}
		questions[name] = item
	}
	state := req.State
	if len(req.Pictures) > 0 {
		parts := []any{}
		if text := stateText(req.State); text != "" {
			parts = append(parts, text)
		}
		for _, p := range req.Pictures {
			parts = append(parts, map[string]any{"type": "image_url", "image_url": map[string]string{
				"url": "data:" + p.MIME + ";base64," + base64.StdEncoding.EncodeToString(p.Data)}})
		}
		state = parts
	}
	body := map[string]any{"model": model, "questions": questions}
	if state != nil {
		body["state"] = state
	}
	return json.Marshal(body)
}

// unreadable is an answer that does not read as the answer asked for: it
// names the question and the start of the answer (docs/spec/models.md,
// decision 15, as every answer of a model).
func unreadable(question, why, answer string) error {
	if question != "" {
		why = fmt.Sprintf("question %q: %s", question, why)
	}
	return &llm.UnreadableError{What: "decision answer", Input: "answer: " + cut(answer, 300), Err: errors.New(why)}
}

// ReadSystemOne reads a System One answer to req.
func ReadSystemOne(raw []byte, req Request) (Result, error) {
	unreadable := func(question, why string) (Result, error) {
		return Result{}, unreadable(question, why, string(raw))
	}
	var body struct {
		Model   string                     `json:"model"`
		Answers map[string]json.RawMessage `json:"answers"`
		Usage   struct {
			InputTokens  int      `json:"input_tokens"`
			OutputTokens int      `json:"output_tokens"`
			Cost         *float64 `json:"cost"`
		} `json:"usage"`
	}
	if err := json.Unmarshal(raw, &body); err != nil {
		return unreadable("", err.Error())
	}
	res := Result{Answers: map[string]Answer{}, Model: body.Model, InputTokens: body.Usage.InputTokens,
		OutputTokens: body.Usage.OutputTokens, NoUsage: body.Usage.InputTokens == 0 && body.Usage.OutputTokens == 0, Cost: body.Usage.Cost}
	for _, name := range slices.Sorted(maps.Keys(req.Questions)) {
		q := req.Questions[name]
		item, ok := body.Answers[name]
		if !ok {
			return unreadable(name, "no answer")
		}
		var a struct {
			Type          Kind            `json:"type"`
			Noul          *float64        `json:"noul"`
			Choice        string          `json:"choice"`
			Score         *float64        `json:"score"`
			Probabilities json.RawMessage `json:"probabilities"`
			Confidence    *float64        `json:"confidence"`
		}
		if err := json.Unmarshal(item, &a); err != nil {
			return unreadable(name, err.Error())
		}
		if a.Type != q.Kind {
			return unreadable(name, fmt.Sprintf("asked %s, answered %q", q.Kind, a.Type))
		}
		ans := Answer{Kind: q.Kind, Confidence: a.Confidence}
		switch q.Kind {
		case YesNo:
			if a.Noul == nil {
				return unreadable(name, "no noul")
			}
			ans.Yes = *a.Noul
		case Choice:
			var probs map[string]float64
			if err := json.Unmarshal(a.Probabilities, &probs); err != nil {
				return unreadable(name, "probabilities: "+err.Error())
			}
			if _, ok := q.Options[a.Choice]; !ok {
				return unreadable(name, fmt.Sprintf("chose %q, which is no option", a.Choice))
			}
			ans.Choice, ans.Options = a.Choice, probs
		case Score:
			var probs map[string]float64
			if err := json.Unmarshal(a.Probabilities, &probs); err != nil {
				return unreadable(name, "probabilities: "+err.Error())
			}
			if a.Score == nil {
				return unreadable(name, "no score")
			}
			ans.Score, ans.Levels = *a.Score, make([]float64, len(q.Levels))
			for i := range q.Levels {
				p, ok := probs[strconv.Itoa(i)]
				if !ok {
					return unreadable(name, fmt.Sprintf("no probability of level %d", i))
				}
				ans.Levels[i] = p
			}
		}
		res.Answers[name] = ans
	}
	return res, nil
}

// Instructions are a generation model's instructions for a decision
// (decision 7).
const Instructions = "You answer questions about a state. Answer each question by its name, " +
	"as the schema says: yes/no questions with true or false, choices with one of the option names, " +
	"scores with the index of the level (0 for the first). Only the JSON."

// Prompt is a generation model's input for a decision: the state and each
// question with what its answers mean.
func Prompt(req Request) string {
	var b strings.Builder
	b.WriteString("State:\n")
	b.WriteString(stateText(req.State))
	b.WriteString("\n\nQuestions:\n")
	for _, name := range slices.Sorted(maps.Keys(req.Questions)) {
		q := req.Questions[name]
		fmt.Fprintf(&b, "- %s: %s\n", name, q.Instructions)
		switch q.Kind {
		case YesNo:
			if q.True != "" {
				fmt.Fprintf(&b, "  true: %s\n", q.True)
			}
			if q.False != "" {
				fmt.Fprintf(&b, "  false: %s\n", q.False)
			}
		case Choice:
			for _, o := range slices.Sorted(maps.Keys(q.Options)) {
				fmt.Fprintf(&b, "  %s: %s\n", o, q.Options[o])
			}
		case Score:
			for i, l := range q.Levels {
				fmt.Fprintf(&b, "  %d: %s\n", i, l)
			}
		}
	}
	return b.String()
}

// Schema is the JSON schema of a generation model's answer.
func Schema(req Request) json.RawMessage {
	props := map[string]any{}
	names := slices.Sorted(maps.Keys(req.Questions))
	for _, name := range names {
		q := req.Questions[name]
		switch q.Kind {
		case YesNo:
			props[name] = map[string]any{"type": "boolean"}
		case Choice:
			props[name] = map[string]any{"type": "string", "enum": slices.Sorted(maps.Keys(q.Options))}
		case Score:
			levels := make([]int, len(q.Levels))
			for i := range levels {
				levels[i] = i
			}
			props[name] = map[string]any{"type": "integer", "enum": levels}
		}
	}
	raw, _ := json.Marshal(map[string]any{"type": "object", "properties": props, "required": names,
		"additionalProperties": false})
	return raw
}

// ReadGenerated reads a generation model's answer to req: what it chose
// gets probability 1, the rest 0.
func ReadGenerated(text string, req Request) (Result, error) {
	unreadable := func(question, why string) (Result, error) {
		return Result{}, unreadable(question, why, text)
	}
	var body map[string]json.RawMessage
	if err := json.Unmarshal([]byte(text), &body); err != nil {
		return unreadable("", err.Error())
	}
	res := Result{Answers: map[string]Answer{}, Generated: true}
	for _, name := range slices.Sorted(maps.Keys(req.Questions)) {
		q := req.Questions[name]
		item, ok := body[name]
		if !ok {
			return unreadable(name, "no answer")
		}
		ans := Answer{Kind: q.Kind}
		switch q.Kind {
		case YesNo:
			var yes bool
			if err := json.Unmarshal(item, &yes); err != nil {
				return unreadable(name, "not true or false")
			}
			if yes {
				ans.Yes = 1
			}
		case Choice:
			var pick string
			if err := json.Unmarshal(item, &pick); err != nil {
				return unreadable(name, "not an option's name")
			}
			if _, ok := q.Options[pick]; !ok {
				return unreadable(name, fmt.Sprintf("chose %q, which is no option", pick))
			}
			ans.Choice, ans.Options = pick, map[string]float64{}
			for o := range q.Options {
				ans.Options[o] = 0
			}
			ans.Options[pick] = 1
		case Score:
			var level int
			if err := json.Unmarshal(item, &level); err != nil || level < 0 || level >= len(q.Levels) {
				return unreadable(name, "not a level's index")
			}
			ans.Score, ans.Levels = float64(level), make([]float64, len(q.Levels))
			ans.Levels[level] = 1
		}
		res.Answers[name] = ans
	}
	return res, nil
}
