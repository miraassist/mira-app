package conversation

import (
	"context"
	"fmt"
	"strings"

	"github.com/miraassist/mira-app/internal/prompt"
)

// Voice is what speaker-id said about a request's voice: the indicators of
// the speaker decision (docs/spec/context-history.md, decisions 10, 11).
// The engine hands one to identify in its context (VoiceFrom); identify
// fills it from the service's answer. Empty fields: not said.
type Voice struct {
	// Previous is the conversation's previous utterance, for identify to
	// pass on to the service.
	Previous string
	// Utterance is the utterance heard in this request, Best and Second the
	// best and second-best person with their scores.
	Utterance          string
	Best, Second       string
	Score, SecondScore float64
	// Similarity is how alike the voice is to the previous utterance's; nil
	// when the service did not say (no previous one, an older service).
	Similarity *float64
}

type voiceKey struct{}

// WithVoice hands identify a Voice to fill.
func WithVoice(ctx context.Context, v *Voice) context.Context {
	return context.WithValue(ctx, voiceKey{}, v)
}

// VoiceFrom is the Voice identify fills for the engine; nil when the engine
// asked for none (a speculative run, a test).
func VoiceFrom(ctx context.Context) *Voice {
	v, _ := ctx.Value(voiceKey{}).(*Voice)
	return v
}

// The bounds of indicator 2 (docs/spec/context-history.md, decision 20):
// starting values. Between two different voices a score of 0.5 to 0.6 is
// common with the first model (speakerid.Threshold), so only a similarity
// as high as an enrolled person's score says "the same voice", and only one
// well below what different voices reach says "another voice".
const (
	sameVoice  = 0.7
	otherVoice = 0.45
	// aheadBy is how far another person has to be ahead to speak against
	// the conversation's person (indicator 1): speakerid.Margin.
	aheadBy = 0.05
)

// String is the indicators in words, for the semantic context log.
func (v *Voice) String() string {
	if v == nil {
		return ""
	}
	var parts []string
	if v.Best != "" {
		parts = append(parts, fmt.Sprintf("voice %s %.2f", v.Best, v.Score))
	}
	if v.Second != "" {
		parts = append(parts, fmt.Sprintf("second %s %.2f", v.Second, v.SecondScore))
	}
	if v.Similarity != nil {
		parts = append(parts, fmt.Sprintf("like the previous voice %.2f", *v.Similarity))
	}
	return strings.Join(parts, ", ")
}

// keep is the speaker decision for a request that continues a conversation
// whose person was known and that identify could not place
// (docs/spec/context-history.md, decision 19): "same voice" keeps the
// conversation's person; "another voice", or another person clearly ahead
// of them, does not; with neither, indicator 3 decides: the conversation
// continues, the person is kept (decision 22). It returns whether the
// person is kept, and how Mira knows.
func (v *Voice) keep(person string) (bool, string) {
	if v == nil {
		return true, prompt.ByConversation
	}
	if v.Similarity != nil {
		switch {
		case *v.Similarity >= sameVoice:
			return true, prompt.BySameVoice
		case *v.Similarity < otherVoice:
			return false, ""
		}
	}
	if v.Best != "" && v.Best != person && v.Score-v.SecondScore >= aheadBy {
		return false, ""
	}
	return true, prompt.ByConversation
}
