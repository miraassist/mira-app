package agent

import (
	"encoding/json"

	"github.com/miraassist/mira-app/internal/jsonschema"
)

// OutputMaxTokens is the least room an answer with an output schema gets,
// whatever the model's max_tokens (docs/spec/schemas.md, decision 8): the
// inbox's reading of a mail with three appointments needed more than the
// default of 1024 (seen 2026-12-06).
const OutputMaxTokens = 4096

// checkSchema reports where an answer or an input does not follow a
// schema; nil when it does (docs/spec/schemas.md, decision 2).
func checkSchema(rawSchema, rawValue json.RawMessage) error {
	return jsonschema.Check(rawSchema, rawValue, "the answer")
}

// noteUnknownKeywords names, once per agent, the keywords of its output
// schema the check does not read (docs/spec/schemas.md, Mira's own check).
func (r *Runtime) noteUnknownKeywords(name string, schema json.RawMessage) {
	if _, done := r.schemaNoted.LoadOrStore(name, true); done {
		return
	}
	if unknown := jsonschema.Unknown(schema); len(unknown) > 0 {
		r.log.Info("output schema has keywords Mira does not check", "agent", name, "keywords", unknown)
	}
}
