package llm

import "context"

// CallUsage is what one answered model call used, as the server named it
// (docs/spec/model-usage.md).
type CallUsage struct {
	// Model is the model asked.
	Model string
	// Prompt are the input tokens, Cached the part of them that came from
	// the provider's cache, Completion the output tokens.
	Prompt, Cached, Completion int
	// NoUsage: the answer named no usage, so the tokens are not known.
	NoUsage bool
}

type uncountedKey struct{}

// Uncounted returns a context whose model calls are not counted as model
// usage: the page's own trial of a model (docs/spec/model-usage.md,
// decision 5).
func Uncounted(ctx context.Context) context.Context {
	return context.WithValue(ctx, uncountedKey{}, true)
}

// Counted says whether a context's model calls are counted.
func Counted(ctx context.Context) bool { return ctx.Value(uncountedKey{}) == nil }

// callUsage is an answer's usage. A call always has input, so an answer
// without any token named none.
func callUsage(model string, resp *ChatResponse) CallUsage {
	return CallUsage{Model: model, Prompt: resp.Usage.PromptTokens, Cached: resp.CachedTokens(),
		Completion: resp.Usage.CompletionTokens,
		NoUsage:    resp.Usage.PromptTokens == 0 && resp.Usage.CompletionTokens == 0 && resp.Usage.TotalTokens == 0}
}
