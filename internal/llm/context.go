package llm

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"slices"
	"strconv"
	"strings"
	"time"
)

// SetAuth puts an API key on a request the way OpenAI-compatible servers
// take it (Authorization: Bearer); Anthropic's own server also gets the
// headers its /models wants. Only there: OpenRouter, given
// anthropic-version, answers /models in Anthropic's form, a page of 20.
func SetAuth(req *http.Request, key string) {
	if key == "" {
		return
	}
	req.Header.Set("Authorization", "Bearer "+key)
	if req.URL.Host == "api.anthropic.com" {
		if !IsSetupToken(key) {
			req.Header.Set("x-api-key", key)
		}
		req.Header.Set("anthropic-version", "2023-06-01")
	}
	setupTokenHeader(req, key)
}

// IsSetupToken tells a token of claude setup-token from an API key by its
// form (docs/spec/subscription-sign-in.md, decision 7).
func IsSetupToken(key string) bool { return strings.HasPrefix(key, "sk-ant-oat") }

// setupTokenHeader marks a call to Anthropic's own server with a setup token
// as one with a subscription's OAuth token: Bearer only, with the beta header
// (decision 7; an assumption, not tried: decision 2).
func setupTokenHeader(req *http.Request, key string) {
	if req.URL.Host == "api.anthropic.com" && IsSetupToken(key) {
		req.Header.Set("anthropic-beta", "oauth-2025-04-20")
	}
}

// Where a context size came from (docs/spec/models.md, Context size).
const (
	ContextFromModels   = "models"   // the server's /models
	ContextFromGemini   = "gemini"   // Google's own model endpoint
	ContextFromLMStudio = "lmstudio" // LM Studio's /api/v0/models, as loaded
)

// contextFields are the names servers give a model's context in /models:
// OpenRouter, Mistral, Anthropic, vLLM, LM Studio.
var contextFields = []string{"context_length", "max_context_length", "max_input_tokens", "max_model_len", "loaded_context_length"}

// contextTimeout bounds each question about a model's context.
const contextTimeout = 10 * time.Second

// ContextSize asks a model server how many tokens of context a model has:
// its /models first; then Google's own model endpoint for Gemini; then LM
// Studio's, which knows the size the model was loaded with. 0 when the
// server does not say; the caller then asks the user.
func ContextSize(ctx context.Context, client *http.Client, baseURL, apiKey, model string) (int, string) {
	if client == nil {
		client = &http.Client{Timeout: contextTimeout}
	}
	base := strings.TrimRight(baseURL, "/")
	get := func(u string, header func(*http.Request)) map[string]any {
		out, _ := getJSON(ctx, client, u, header)
		return out
	}
	auth := func(r *http.Request) { SetAuth(r, apiKey) }
	if n := fromList(get(base+"/models", auth), model); n > 0 {
		return n, ContextFromModels
	}
	if u, err := url.Parse(base); err == nil && u.Host == "generativelanguage.googleapis.com" {
		m := get("https://generativelanguage.googleapis.com/v1beta/models/"+url.PathEscape(strings.TrimPrefix(model, "models/")),
			func(r *http.Request) { r.Header.Set("x-goog-api-key", apiKey) })
		if n := number(m["inputTokenLimit"]); n > 0 {
			return n, ContextFromGemini
		}
	}
	root := strings.TrimSuffix(base, "/v1")
	if list := get(root+"/api/v0/models", auth); list != nil {
		for _, m := range entries(list) {
			if m["id"] == model {
				if n := number(m["loaded_context_length"]); n > 0 {
					return n, ContextFromLMStudio
				}
			}
		}
	}
	return 0, ""
}

// ListModels asks a model server for the models it offers (GET /models).
func ListModels(ctx context.Context, client *http.Client, baseURL, apiKey string) ([]string, error) {
	if client == nil {
		client = &http.Client{Timeout: contextTimeout}
	}
	list, err := getJSON(ctx, client, strings.TrimRight(baseURL, "/")+"/models", func(r *http.Request) { SetAuth(r, apiKey) })
	if err != nil {
		return nil, err
	}
	var out []string
	for _, m := range entries(list) {
		if id, _ := m["id"].(string); id != "" {
			out = append(out, strings.TrimPrefix(id, "models/"))
		}
	}
	if len(out) == 0 {
		return nil, errors.New("the server names no models")
	}
	slices.Sort(out)
	return out, nil
}

// getJSON reads one JSON object from a model server.
func getJSON(ctx context.Context, client *http.Client, u string, header func(*http.Request)) (map[string]any, error) {
	// real time: a bound of asking the model server; no test waits for it
	cctx, cancel := context.WithTimeout(ctx, contextTimeout)
	defer cancel()
	req, err := http.NewRequestWithContext(cctx, http.MethodGet, u, nil)
	if err != nil {
		return nil, err
	}
	header(req)
	resp, err := client.Do(req)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("GET %s: the server answers %s", req.URL.Redacted(), resp.Status)
	}
	var out map[string]any
	if err := json.NewDecoder(io.LimitReader(resp.Body, 8<<20)).Decode(&out); err != nil {
		return nil, errors.New("not an OpenAI-compatible list of models")
	}
	return out, nil
}

// fromList finds a model in a /models answer and reads its context.
func fromList(list map[string]any, model string) int {
	for _, m := range entries(list) {
		id, _ := m["id"].(string)
		if id != model && strings.TrimPrefix(id, "models/") != model {
			continue
		}
		for _, f := range contextFields {
			if n := number(m[f]); n > 0 {
				return n
			}
		}
	}
	return 0
}

func entries(list map[string]any) []map[string]any {
	data, _ := list["data"].([]any)
	out := make([]map[string]any, 0, len(data))
	for _, d := range data {
		if m, ok := d.(map[string]any); ok {
			out = append(out, m)
		}
	}
	return out
}

func number(v any) int {
	if f, ok := v.(float64); ok && f > 0 {
		return int(f)
	}
	return 0
}

// DecisionOffer is a decision model a server offers, with its context and
// its price when the server names them (docs/spec/decision-models.md,
// decision 9).
type DecisionOffer struct {
	ID            string
	ContextTokens int
	// PricePerMillion is USD per million input tokens; nil when unnamed.
	PricePerMillion *float64
}

// ListDecisionModels asks a model server for its decision models: GET
// /models?output_modalities=decisions (OpenRouter's filter, tried
// 2026-12-12). Entries that name their output modalities are kept only
// when one is "decisions"; a server that names none (an own server) gives
// its whole list (decision-models.md, Open 1).
func ListDecisionModels(ctx context.Context, client *http.Client, baseURL, apiKey string) ([]DecisionOffer, error) {
	if client == nil {
		client = &http.Client{Timeout: contextTimeout}
	}
	list, err := getJSON(ctx, client, strings.TrimRight(baseURL, "/")+"/models?output_modalities=decisions",
		func(r *http.Request) { SetAuth(r, apiKey) })
	if err != nil {
		return nil, err
	}
	var out []DecisionOffer
	for _, m := range entries(list) {
		id, _ := m["id"].(string)
		if id == "" {
			continue
		}
		if arch, ok := m["architecture"].(map[string]any); ok {
			if mods, ok := arch["output_modalities"].([]any); ok && !slices.Contains(mods, any("decisions")) {
				continue
			}
		}
		o := DecisionOffer{ID: strings.TrimPrefix(id, "models/")}
		for _, f := range contextFields {
			if n := number(m[f]); n > 0 {
				o.ContextTokens = n
				break
			}
		}
		if pricing, ok := m["pricing"].(map[string]any); ok {
			if s, ok := pricing["prompt"].(string); ok {
				if p, err := strconv.ParseFloat(s, 64); err == nil && p >= 0 {
					per := p * 1e6
					o.PricePerMillion = &per
				}
			}
		}
		out = append(out, o)
	}
	if len(out) == 0 {
		return nil, errors.New("the server names no decision models")
	}
	slices.SortFunc(out, func(a, b DecisionOffer) int { return strings.Compare(a.ID, b.ID) })
	return out, nil
}
