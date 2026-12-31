package ui

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"time"

	"github.com/miraassist/mira-app/internal/api"
	"github.com/miraassist/mira-app/internal/llm"
)

// Editing models, agents and skills (docs/spec/editing.md): the page
// changes mira.yaml and a skill's SKILL.md; the changes hold after a restart.

// Editor changes what Mira loads at start.
type Editor interface {
	// State is what the forms start from: the entries as the files say now,
	// not as Mira loaded them.
	State(ctx context.Context) EditState
	SaveModel(ctx context.Context, name string, m ModelEdit) error
	DeleteModel(ctx context.Context, name string) error
	SaveAgent(ctx context.Context, name string, a AgentEdit) error
	DeleteAgent(ctx context.Context, name string) error
	SaveSkill(ctx context.Context, name string, s SkillEdit) error
	// SaveGettingToKnow switches getting to know on or off
	// (docs/spec/getting-to-know.md, decision 1); it holds after a restart.
	SaveGettingToKnow(ctx context.Context, on bool) error
	// SaveMusicAssistant writes or removes the token of Music Assistant's
	// interface (docs/spec/music-players.md, decision 70).
	SaveMusicAssistant(ctx context.Context, m MusicAssistantEdit) error
	// SaveSearXNG tries the address of an own SearXNG server and writes it,
	// or removes it (docs/spec/web-search.md); it holds after a restart.
	SaveSearXNG(ctx context.Context, s SearXNGEdit) error
	// CheckMCP connects to a skill's MCP server with what the form says.
	CheckMCP(ctx context.Context, skill string, c MCPCheckRequest) MCPCheckResult
	// ModelCheck tries a model with a real request and, when it answers,
	// asks its server how much context it has.
	ModelCheck(ctx context.Context, c ModelRequest) ModelCheckResult
	// ModelList asks a model's server which models it offers.
	ModelList(ctx context.Context, c ModelRequest) ModelListResult
	// SignIn starts a model's sign-in with a ChatGPT subscription, SignInState
	// is how it stands, SignOut ends it (docs/spec/subscription-sign-in.md).
	SignIn(ctx context.Context, name string) (SignInState, error)
	SignInState(name string) SignInState
	SignOut(ctx context.Context, name string) error
	// Restart starts Mira anew, after the answer went out.
	Restart()
}

// EditState is the editable entries and what holds for editing.
type EditState struct {
	// File is the mira.yaml the page writes; ReadOnly says why it cannot.
	File     string `json:"file"`
	ReadOnly string `json:"read_only,omitempty"`
	// Encrypted: the secrets file is encrypted (MIRA_SECRET_KEY).
	Encrypted bool `json:"encrypted"`
	// RestartNeeded: something was saved since Mira started that holds
	// after a restart; RestartAt is when Mira restarts by herself, 15 s after
	// the last such save (docs/spec/editing.md, decision 13); Started is
	// when this run of the service started, so the page sees her back.
	RestartNeeded bool   `json:"restart_needed"`
	RestartAt     string `json:"restart_at,omitempty"`
	// RestartIn is the time to RestartAt in seconds on the service's clock,
	// so the page counts down without trusting its own clock.
	RestartIn float64              `json:"restart_in,omitempty"`
	Started   string               `json:"started,omitempty"`
	Models    map[string]ModelEdit `json:"models"`
	Agents    map[string]AgentEdit `json:"agents"`
	Skills    map[string]SkillEdit `json:"skills"`
	// GettingToKnow is memory.getting_to_know as the file says now.
	GettingToKnow bool `json:"getting_to_know"`
	// MusicAssistant says whether Music Assistant's token is set; never
	// its value.
	MusicAssistant MusicAssistantEdit `json:"music_assistant"`
	// SearXNG is the own SearXNG server as the file says now.
	SearXNG SearXNGEdit `json:"searxng"`
	// Providers are the cloud providers the model form offers.
	Providers []llm.Provider `json:"providers"`
}

// MusicAssistantEdit is the token of Music Assistant's interface
// (docs/spec/music-players.md, part 12). Token is write only: empty keeps
// it, Remove takes it away; TokenSet says whether one is set.
type MusicAssistantEdit struct {
	Token    string `json:"token,omitempty"`
	Remove   bool   `json:"remove,omitempty"`
	TokenSet bool   `json:"token_set"`
}

// SearXNGEdit is the address of an own SearXNG server
// (docs/spec/web-search.md); Remove takes it away.
type SearXNGEdit struct {
	URL    string `json:"url"`
	Remove bool   `json:"remove,omitempty"`
}

// GettingToKnowEdit is the switch of getting to know.
type GettingToKnowEdit struct {
	On bool `json:"on"`
}

// ModelEdit is a model's form. Token is write only: empty keeps it,
// TokenClear removes it; TokenSet says whether there is one.
type ModelEdit struct {
	Name string `json:"name,omitempty"`
	// Kind is "decision" for a decision model, "" for a generation model
	// (docs/spec/decision-models.md).
	Kind            string   `json:"kind,omitempty"`
	Endpoint        string   `json:"endpoint"`
	Model           string   `json:"model"`
	Privacy         string   `json:"privacy"`
	Parallel        int      `json:"parallel,omitempty"`
	Fallback        string   `json:"fallback,omitempty"`
	ContextTokens   int      `json:"context_tokens,omitempty"`
	ReasoningEffort string   `json:"reasoning_effort,omitempty"`
	Temperature     *float64 `json:"temperature,omitempty"`
	MaxToolRounds   int      `json:"max_tool_rounds,omitempty"`
	Timeout         string   `json:"timeout,omitempty"`
	Token           string   `json:"token,omitempty"`
	TokenClear      bool     `json:"token_clear,omitempty"`
	TokenSet        bool     `json:"token_set"`
	// Subscription: the model is signed in with a ChatGPT subscription
	// (token: subscription), not a key (docs/spec/subscription-sign-in.md).
	Subscription bool `json:"subscription,omitempty"`
	// WarmSlots keeps one prompt warm in two llama.cpp slots
	// (docs/spec/warm-slot.md).
	WarmSlots bool `json:"warm_slots,omitempty"`
	// Warmup is the switch "Vorwärmen": warmup_on_start and
	// warmup_on_prefix_change of a local model (docs/spec/models.md, step 7).
	Warmup bool `json:"warmup,omitempty"`
	// FromHA: main still in the database from an older setup, laid over
	// mira.yaml, so it is read only here (docs/spec/main-in-file.md,
	// decision 3).
	FromHA bool `json:"from_ha,omitempty"`
	// MoveError is why that main could not move into mira.yaml.
	MoveError string `json:"move_error,omitempty"`
	// InFile: the entry is in mira.yaml (else Mira's default).
	InFile bool `json:"in_file"`
}

// AgentEdit is an agent's form. Own agents (Mira's) take only model and
// privacy; Input and Output are YAML text.
type AgentEdit struct {
	Name         string   `json:"name,omitempty"`
	Own          bool     `json:"own,omitempty"`
	Description  string   `json:"description,omitempty"`
	Model        string   `json:"model,omitempty"`
	Privacy      string   `json:"privacy,omitempty"`
	Context      string   `json:"context,omitempty"`
	Tools        []string `json:"tools,omitempty"`
	ToolsWord    string   `json:"tools_word,omitempty"`
	Rights       []string `json:"rights,omitempty"`
	Conversation bool     `json:"conversation,omitempty"`
	MaxRounds    int      `json:"max_rounds,omitempty"`
	Instructions string   `json:"instructions,omitempty"`
	Input        string   `json:"input,omitempty"`
	Output       string   `json:"output,omitempty"`
	// UsedBy is who uses it; while there is someone it cannot be deleted.
	UsedBy []string `json:"used_by,omitempty"`
}

// SkillEdit is a skill's form. Settings holds the values as written (a
// secret one empty, SecretSet saying whether it is set); the rest only for
// the user's own skills (Own).
type SkillEdit struct {
	Enabled     bool              `json:"enabled"`
	Settings    map[string]string `json:"settings,omitempty"`
	SettingDefs []SettingDef      `json:"setting_defs,omitempty"`
	Own         bool              `json:"own,omitempty"`
	// ReadOnly says why the SKILL.md cannot be written.
	ReadOnly    string `json:"read_only,omitempty"`
	Description string `json:"description,omitempty"`
	Guide       string `json:"guide,omitempty"`
	Agents      string `json:"agents,omitempty"`
	Target      string `json:"target,omitempty"`
	MCP         string `json:"mcp,omitempty"`
	// Parts says which of Description … MCP a save changes; the others
	// stay as they are.
	Parts []string `json:"parts,omitempty"`
	// SwitchOff are skills that may not be on together with this one
	// (SkillInfo.Excludes), switched off in the same write when it is
	// switched on (docs/spec/mealie-cooking.md, decision 15).
	SwitchOff []string `json:"switch_off,omitempty"`
}

// SettingDef is a setting a skill declares.
type SettingDef struct {
	Name string `json:"name"`
	// Label is the name the page shows; the key when empty (docs/spec/setting-labels.md).
	Label       string `json:"label,omitempty"`
	Description string `json:"description,omitempty"`
	Required    bool   `json:"required,omitempty"`
	Secret      bool   `json:"secret,omitempty"`
	SecretSet   bool   `json:"secret_set,omitempty"`
}

// MCPCheckRequest is the skill's settings as the form has them; an empty
// one takes what is set.
type MCPCheckRequest struct {
	Settings map[string]string `json:"settings,omitempty"`
}

// ModelRequest is a model as the form has it; an empty token takes the one
// the model named Name has.
type ModelRequest struct {
	Name     string `json:"name,omitempty"`
	Kind     string `json:"kind,omitempty"`
	Endpoint string `json:"endpoint"`
	Model    string `json:"model,omitempty"`
	Token    string `json:"token,omitempty"`
	Privacy  string `json:"privacy,omitempty"`
}

// ModelCheckResult says whether the model answered; when it did,
// ContextTokens is what its server says, else the size that holds without
// an entry. Reason is the setup's: unreachable, bad_key, no_model,
// no_tools, server_error.
type ModelCheckResult struct {
	OK            bool   `json:"ok"`
	Reason        string `json:"reason,omitempty"`
	Error         string `json:"error,omitempty"`
	ContextTokens int    `json:"context_tokens,omitempty"`
	// PricePerMillion is a decision model's price per million input
	// tokens, when its server names it (docs/spec/decision-models.md,
	// decision 9).
	PricePerMillion *float64 `json:"price_per_million,omitempty"`
}

// SignInState is a model's sign-in with a subscription: none, waiting (with
// the code the user enters at the URL), signed_in, failed or expired (with
// the reason).
type SignInState struct {
	State string `json:"state"`
	Code  string `json:"code,omitempty"`
	URL   string `json:"url,omitempty"`
	Error string `json:"error,omitempty"`
}

// ModelListResult is what the server offers, or why it did not say.
type ModelListResult struct {
	Models []string `json:"models"`
	Error  string   `json:"error,omitempty"`
}

// MCPCheckResult is how the connection went.
type MCPCheckResult struct {
	OK      bool     `json:"ok"`
	MS      int64    `json:"ms"`
	Tools   int      `json:"tools"`
	Missing []string `json:"missing,omitempty"`
	Error   string   `json:"error,omitempty"`
	// Contacts and Books are a phone book's (the skill telefon), instead of
	// a server's tools.
	Contacts int      `json:"contacts,omitempty"`
	Books    []string `json:"books,omitempty"`
}

func (h *Handler) editRoutes() {
	h.mux.Handle(pageRoute(api.Route{Method: "GET", Path: "/v1/ui/edit", Right: api.PageView, Query: []api.Param{{Name: "lang", Description: "The page's language: the skills' texts come in it (docs/spec/i18n.md, step 3)"}}, Summary: "Models, agents and skills as the page edits them", Response: EditState{}, Errors: []int{403, 404}}), h.auth(h.editState))
	h.mux.Handle(pageRoute(api.Route{Method: "PUT", Path: "/v1/ui/edit/models/{name}", Right: api.ConfigEdit, Summary: "Save a model", Request: ModelEdit{}, Response: EditState{}, Errors: []int{400, 403, 404, 422}}), h.auth(h.editSave(func(ctx context.Context, e Editor, name string, raw json.RawMessage) error {
		var m ModelEdit
		if err := json.Unmarshal(raw, &m); err != nil {
			return errBadBody
		}
		return e.SaveModel(ctx, name, m)
	})))
	h.mux.Handle(pageRoute(api.Route{Method: "DELETE", Path: "/v1/ui/edit/models/{name}", Right: api.ConfigEdit, Summary: "Delete a model", Response: EditState{}, Errors: []int{403, 404, 422}}), h.auth(h.editSave(func(ctx context.Context, e Editor, name string, _ json.RawMessage) error {
		return e.DeleteModel(ctx, name)
	})))
	h.mux.Handle(pageRoute(api.Route{Method: "PUT", Path: "/v1/ui/edit/agents/{name}", Right: api.ConfigEdit, Summary: "Save an agent", Request: AgentEdit{}, Response: EditState{}, Errors: []int{400, 403, 404, 422}}), h.auth(h.editSave(func(ctx context.Context, e Editor, name string, raw json.RawMessage) error {
		var a AgentEdit
		if err := json.Unmarshal(raw, &a); err != nil {
			return errBadBody
		}
		return e.SaveAgent(ctx, name, a)
	})))
	h.mux.Handle(pageRoute(api.Route{Method: "DELETE", Path: "/v1/ui/edit/agents/{name}", Right: api.ConfigEdit, Summary: "Delete an agent", Response: EditState{}, Errors: []int{403, 404, 422}}), h.auth(h.editSave(func(ctx context.Context, e Editor, name string, _ json.RawMessage) error {
		return e.DeleteAgent(ctx, name)
	})))
	h.mux.Handle(pageRoute(api.Route{Method: "PUT", Path: "/v1/ui/edit/skills/{name}", Right: api.ConfigEdit, Summary: "Save a skill's settings", Request: SkillEdit{}, Response: EditState{}, Errors: []int{400, 403, 404, 422}}), h.auth(h.editSave(func(ctx context.Context, e Editor, name string, raw json.RawMessage) error {
		var s SkillEdit
		if err := json.Unmarshal(raw, &s); err != nil {
			return errBadBody
		}
		return e.SaveSkill(ctx, name, s)
	})))
	h.mux.Handle(pageRoute(api.Route{Method: "PUT", Path: "/v1/ui/edit/getting-to-know", Right: api.ConfigEdit, Summary: "Switch getting to know on or off", Request: GettingToKnowEdit{}, Response: EditState{}, Errors: []int{400, 403, 404, 422}}), h.auth(h.editSave(func(ctx context.Context, e Editor, _ string, raw json.RawMessage) error {
		var g GettingToKnowEdit
		if err := json.Unmarshal(raw, &g); err != nil {
			return errBadBody
		}
		return e.SaveGettingToKnow(ctx, g.On)
	})))
	h.mux.Handle(pageRoute(api.Route{Method: "PUT", Path: "/v1/ui/edit/music-assistant", Right: api.ConfigEdit, Summary: "Set or remove Music Assistant's token", Request: MusicAssistantEdit{}, Response: EditState{}, Errors: []int{400, 403, 404, 422}}), h.auth(h.editSave(func(ctx context.Context, e Editor, _ string, raw json.RawMessage) error {
		var m MusicAssistantEdit
		if err := json.Unmarshal(raw, &m); err != nil {
			return errBadBody
		}
		return e.SaveMusicAssistant(ctx, m)
	})))
	h.mux.Handle(pageRoute(api.Route{Method: "PUT", Path: "/v1/ui/edit/searxng", Right: api.ConfigEdit, Summary: "Set or remove the address of an own SearXNG server", Request: SearXNGEdit{}, Response: EditState{}, Errors: []int{400, 403, 404, 422}}), h.auth(h.editSave(func(ctx context.Context, e Editor, _ string, raw json.RawMessage) error {
		var s SearXNGEdit
		if err := json.Unmarshal(raw, &s); err != nil {
			return errBadBody
		}
		return e.SaveSearXNG(ctx, s)
	})))
	h.mux.Handle(pageRoute(api.Route{Method: "POST", Path: "/v1/ui/edit/skills/{name}/mcp-check", Right: api.SkillsTry, Summary: "Check a skill's MCP server", Request: MCPCheckRequest{}, Response: MCPCheckResult{}, Errors: []int{400, 403, 404}}), h.auth(h.mcpCheck))
	h.mux.Handle(pageRoute(api.Route{Method: "POST", Path: "/v1/ui/edit/model-check", Right: api.SkillsTry, Summary: "Check a model before saving it", Request: ModelRequest{}, Response: ModelCheckResult{}, Errors: []int{400, 403, 404}}), h.auth(h.modelCheck))
	h.mux.Handle(pageRoute(api.Route{Method: "POST", Path: "/v1/ui/edit/model-list", Right: api.SkillsTry, Summary: "List a server's models", Request: ModelRequest{}, Response: ModelListResult{}, Errors: []int{400, 403, 404}}), h.auth(h.modelList))
	h.mux.Handle(pageRoute(api.Route{Method: "POST", Path: "/v1/ui/edit/models/{name}/sign-in", Right: api.ConfigEdit, Summary: "Start a model's sign-in with a ChatGPT subscription", Response: SignInState{}, Errors: []int{403, 404, 422}}), h.auth(h.signIn))
	h.mux.Handle(pageRoute(api.Route{Method: "GET", Path: "/v1/ui/edit/models/{name}/sign-in", Right: api.ConfigEdit, Summary: "How a model's sign-in stands", Response: SignInState{}, Errors: []int{403, 404}}), h.auth(h.signInState))
	h.mux.Handle(pageRoute(api.Route{Method: "DELETE", Path: "/v1/ui/edit/models/{name}/sign-in", Right: api.ConfigEdit, Summary: "Sign a model out of its subscription", Response: SignInState{}, Errors: []int{403, 404, 422}}), h.auth(h.signOut))
	h.mux.Handle(pageRoute(api.Route{Method: "POST", Path: "/v1/ui/restart", Right: api.ConfigEdit, Summary: "Restart the service to apply settings (202)", Response: Restarting{}, Status: http.StatusAccepted, Errors: []int{403, 404}}), h.auth(h.restart))
}

var errBadBody = errors.New("the body is not a valid form")

func (h *Handler) editState(w http.ResponseWriter, r *http.Request) {
	if h.opts.Editor == nil {
		writeError(w, http.StatusNotFound, "editing is not available")
		return
	}
	writeJSON(w, http.StatusOK, h.opts.Editor.State(pageLang(r)))
}

// editSave runs a change and answers with the new state; a refused change
// says why (422).
func (h *Handler) editSave(fn func(ctx context.Context, e Editor, name string, raw json.RawMessage) error) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		if h.opts.Editor == nil {
			writeError(w, http.StatusNotFound, "editing is not available")
			return
		}
		var raw json.RawMessage
		if r.Method == http.MethodPut {
			if err := json.NewDecoder(http.MaxBytesReader(w, r.Body, 1<<20)).Decode(&raw); err != nil {
				writeError(w, http.StatusBadRequest, errBadBody.Error())
				return
			}
		}
		name := r.PathValue("name")
		if err := fn(pageLang(r), h.opts.Editor, name, raw); err != nil {
			writeError(w, http.StatusUnprocessableEntity, err.Error())
			return
		}
		h.log.Info("changed on the page", "path", r.URL.Path, "method", r.Method)
		writeJSON(w, http.StatusOK, h.opts.Editor.State(pageLang(r)))
	}
}

// mcpTimeout bounds a connection test.
const mcpTimeout = 20 * time.Second

func (h *Handler) mcpCheck(w http.ResponseWriter, r *http.Request) {
	if h.opts.Editor == nil {
		writeError(w, http.StatusNotFound, "editing is not available")
		return
	}
	var c MCPCheckRequest
	if err := json.NewDecoder(http.MaxBytesReader(w, r.Body, 1<<16)).Decode(&c); err != nil {
		writeError(w, http.StatusBadRequest, errBadBody.Error())
		return
	}
	// real time: a bound of a check the page runs; no test waits for it
	ctx, cancel := context.WithTimeout(r.Context(), mcpTimeout)
	defer cancel()
	writeJSON(w, http.StatusOK, h.opts.Editor.CheckMCP(ctx, r.PathValue("name"), c))
}

func (h *Handler) modelCheck(w http.ResponseWriter, r *http.Request) {
	if h.opts.Editor == nil {
		writeError(w, http.StatusNotFound, "editing is not available")
		return
	}
	var c ModelRequest
	if err := json.NewDecoder(http.MaxBytesReader(w, r.Body, 1<<16)).Decode(&c); err != nil || c.Endpoint == "" || c.Model == "" {
		writeError(w, http.StatusBadRequest, "endpoint and model are needed")
		return
	}
	writeJSON(w, http.StatusOK, h.opts.Editor.ModelCheck(r.Context(), c))
}

func (h *Handler) modelList(w http.ResponseWriter, r *http.Request) {
	if h.opts.Editor == nil {
		writeError(w, http.StatusNotFound, "editing is not available")
		return
	}
	var c ModelRequest
	if err := json.NewDecoder(http.MaxBytesReader(w, r.Body, 1<<16)).Decode(&c); err != nil || c.Endpoint == "" {
		writeError(w, http.StatusBadRequest, "the endpoint is needed")
		return
	}
	// real time: a bound of a check the page runs; no test waits for it
	ctx, cancel := context.WithTimeout(r.Context(), mcpTimeout)
	defer cancel()
	writeJSON(w, http.StatusOK, h.opts.Editor.ModelList(ctx, c))
}

func (h *Handler) signIn(w http.ResponseWriter, r *http.Request) {
	if h.opts.Editor == nil {
		writeError(w, http.StatusNotFound, "editing is not available")
		return
	}
	st, err := h.opts.Editor.SignIn(r.Context(), r.PathValue("name"))
	if err != nil {
		writeError(w, http.StatusUnprocessableEntity, err.Error())
		return
	}
	writeJSON(w, http.StatusOK, st)
}

func (h *Handler) signInState(w http.ResponseWriter, r *http.Request) {
	if h.opts.Editor == nil {
		writeError(w, http.StatusNotFound, "editing is not available")
		return
	}
	writeJSON(w, http.StatusOK, h.opts.Editor.SignInState(r.PathValue("name")))
}

func (h *Handler) signOut(w http.ResponseWriter, r *http.Request) {
	if h.opts.Editor == nil {
		writeError(w, http.StatusNotFound, "editing is not available")
		return
	}
	name := r.PathValue("name")
	if err := h.opts.Editor.SignOut(r.Context(), name); err != nil {
		writeError(w, http.StatusUnprocessableEntity, err.Error())
		return
	}
	writeJSON(w, http.StatusOK, h.opts.Editor.SignInState(name))
}

func (h *Handler) restart(w http.ResponseWriter, r *http.Request) {
	if h.opts.Editor == nil {
		writeError(w, http.StatusNotFound, "editing is not available")
		return
	}
	h.log.Info("restart asked for on the page")
	writeJSON(w, http.StatusAccepted, Restarting{Restarting: true})
	if f, ok := w.(http.Flusher); ok {
		f.Flush()
	}
	go h.opts.Editor.Restart()
}
