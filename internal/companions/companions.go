// Package companions keeps the companion services that registered themselves with Mira and passes their page's
// calls on to them (docs/spec/companions.md).
package companions

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"log/slog"
	"net/http"
	"net/url"
	"regexp"
	"strconv"
	"strings"
	"time"
	"unicode/utf8"

	"github.com/miraassist/mira-app/internal/access"
	"github.com/miraassist/mira-app/internal/api"
	"github.com/miraassist/mira-app/internal/clock"
	"github.com/miraassist/mira-app/internal/store"
)

// Limits of decisions 6 and 7.
const (
	maxTitle = 32
	maxBody  = 1 << 20
	timeout  = 10 * time.Second
	// pingTimeout bounds the call back at a registration (decision 26).
	pingTimeout = 5 * time.Second
	// maxSkillsPage bounds a registration's skills page (decision 29).
	maxSkillsPage = 64
)

var nameRE = regexp.MustCompile(`^[a-z][a-z0-9-]{0,31}$`)

// Companion is a registration as the page sees it: no token. SkillsPage is
// the path of its skills page under its page, empty for none (decision 29).
type Companion struct {
	Name       string `json:"name"`
	Title      string `json:"title"`
	SkillsPage string `json:"skills_page,omitempty"`
}

// Registration is the body of PUT /v1/companions/{name}. SkillsPage is
// optional: a path under the companion's page ("skills/") Mira's page shows
// as a tab "<title> Skills" (decision 29).
type Registration struct {
	Title      string `json:"title"`
	URL        string `json:"url"`
	Token      string `json:"token"`
	SkillsPage string `json:"skills_page,omitempty"`
	// SpeakerID is the speaker recognition it offers, optional
	// (docs/spec/companions.md, decisions 40 to 44).
	SpeakerID *SpeakerID `json:"speaker_id,omitempty"`
}

// SpeakerID is the address of a speaker-id service's API and its token.
type SpeakerID struct {
	URL   string `json:"url"`
	Token string `json:"token"`
}

// Registered is the answer to a registration: Mira's Home Assistant, which
// the companion works with as Mira does (decision 31).
type Registered struct {
	HomeAssistant *HomeAssistant `json:"home_assistant,omitempty"`
}

// HomeAssistant is Mira's ha.url and ha.token.
type HomeAssistant struct {
	URL   string `json:"url"`
	Token string `json:"token"`
}

// Errors is a 400's answer: what is wrong per field.
type Errors struct {
	Errors map[string]string `json:"errors"`
}

// Accepted is the answer of a reload.
type Accepted struct {
	Restarting bool `json:"restarting"`
}

// Handler keeps the companions.
type Handler struct {
	Store   *store.Store
	Log     *slog.Logger
	Restart func() // the service's restart, after the answer is written (decision 10)
	Client  *http.Client
	// Models are Mira's models for a companion's completion (decisions 13
	// to 20); Clock bounds its call. Without Models every model is unknown.
	Models func() map[string]Model
	Clock  clock.Clock
	// Wake connects the MCP servers under a registered companion's address
	// that are not connected (decision 21); nil for none.
	Wake func(ctx context.Context, url string)
	// HomeAssistant gives Mira's ha.url and ha.token for the answer to a
	// registration (decision 31); nil leaves it out.
	HomeAssistant func() (url, token string)
	// Tokens keeps the companion tokens (decisions 49, 53, 56).
	Tokens Tokens
	// Notify shows and Dismiss removes a notification in Home Assistant for
	// a pairing request (decisions 45, 58); nil for none.
	Notify  func(ctx context.Context, id, title, message string) error
	Dismiss func(ctx context.Context, id string) error
	// Language is Mira's language for the notification's text ("de", "en").
	Language func() string

	pairing pairing
}

// Tokens are the access tokens as the companions need them: a token kept
// in the database is remembered, a deleted one forgotten; deleting a
// companion token deletes its registration.
type Tokens interface {
	// PinCompanionKey keeps a companion's public key; an empty key forgets
	// any before it.
	PinCompanionKey(ctx context.Context, companion, publicKey string) error
	Remember(t store.AccessToken)
	Forget(ts ...store.AccessToken)
	Delete(ctx context.Context, id string) (access.Token, error)
}

func (h *Handler) log() *slog.Logger {
	if h.Log != nil {
		return h.Log
	}
	return slog.Default()
}

func (h *Handler) client() *http.Client {
	if h.Client != nil {
		return h.Client
	}
	return &http.Client{Timeout: timeout}
}

// Register adds the companions' own routes: registering and reloading (decisions 5, 6, 10).
func (h *Handler) Register(mux *api.Mux) {
	const tag = api.TagAccess
	mux.Handle(api.Route{Method: http.MethodPut, Path: "/v1/companions/{name}", Right: api.CompanionRegister, Tag: tag,
		Summary: "A companion service registers itself (with its companion token); the answer has Mira's Home Assistant",
		Request: Registration{}, Response: Registered{}, Status: http.StatusOK, Errors: []int{400, 403, 422, 500}}, h.put)
	mux.Handle(api.Route{Method: http.MethodDelete, Path: "/v1/companions/{name}", Right: api.CompanionRegister, Tag: tag,
		Summary: "A companion service removes its registration", Status: http.StatusNoContent,
		Errors: []int{403, 404, 500}}, h.delete)
	mux.Handle(api.Route{Method: http.MethodPost, Path: "/v1/skills/reload", Right: api.SkillsReload, Tag: api.TagSkills,
		Summary: "Read the skills again: the service restarts (docs/spec/companions.md)", Response: Accepted{},
		Status: http.StatusAccepted, Errors: []int{401}}, h.reload)
	h.registerComplete(mux)
	h.registerPairing(mux)
}

// companion is the caller when it is a companion token (docs/spec/companions.md, decision 49).
func companion(r *http.Request) (access.Caller, bool) {
	c, ok := access.CallerFrom(r.Context())
	return c, ok && c.TokenID != "" && c.Has(access.RoleCompanion)
}

// refusedRegistration is the 403 of a registration without a companion token (decision 47).
const refusedRegistration = "only a companion token registers a companion; pair the companion on Mira's page"

// check finds what is wrong with a registration's or a pairing request's fields, per field.
func check(name, title, rawURL, token string) map[string]string {
	errs := map[string]string{}
	if !nameRE.MatchString(name) {
		errs["name"] = fmt.Sprintf("%q is not a name like pro (lower case, digits, -, at most 32)", name)
	}
	if title == "" || utf8.RuneCountInString(title) > maxTitle {
		errs["title"] = "a title of 1 to 32 characters"
	}
	if u, err := url.Parse(rawURL); err != nil || (u.Scheme != "http" && u.Scheme != "https") || u.Host == "" {
		errs["url"] = fmt.Sprintf("%q is not an address like http://host:8792", rawURL)
	}
	if token == "" {
		errs["token"] = "a token is needed"
	}
	return errs
}

func (h *Handler) put(w http.ResponseWriter, r *http.Request) {
	c, ok := companion(r)
	if !ok {
		writeJSON(w, http.StatusForbidden, map[string]string{"error": refusedRegistration})
		return
	}
	name := r.PathValue("name")
	var reg Registration
	errs := map[string]string{}
	if err := json.NewDecoder(http.MaxBytesReader(w, r.Body, 64<<10)).Decode(&reg); err != nil {
		errs["body"] = "not a registration: " + err.Error()
	}
	for k, v := range check(name, reg.Title, reg.URL, reg.Token) {
		errs[k] = v
	}
	if why := skillsPageProblem(reg.SkillsPage); why != "" {
		errs["skills_page"] = why
	}
	// Its form only; nothing is called (decision 42).
	var speakerURL, speakerToken string
	if sp := reg.SpeakerID; sp != nil {
		if u, err := url.Parse(sp.URL); err != nil || (u.Scheme != "http" && u.Scheme != "https") || u.Host == "" {
			errs["speaker_id.url"] = fmt.Sprintf("%q is not an address like http://host:8792/speaker-id", sp.URL)
		}
		if sp.Token == "" {
			errs["speaker_id.token"] = "a token is needed"
		}
		speakerURL, speakerToken = strings.TrimRight(sp.URL, "/"), sp.Token
	}
	if len(errs) > 0 {
		h.Log.Warn("a companion's registration refused", "name", name, "token", c.Name, "errors", errs)
		writeJSON(w, http.StatusBadRequest, Errors{Errors: errs})
		return
	}
	// The name is the token's (decision 57).
	own, err := h.Store.CompanionOfToken(r.Context(), c.TokenID)
	switch {
	case errors.Is(err, store.ErrNotFound):
		h.Log.Warn("a companion token without its registration registers; refused", "name", name, "token", c.Name)
		writeJSON(w, http.StatusForbidden, map[string]string{"error": "this token's companion is no longer registered; pair it anew on Mira's page"})
		return
	case err != nil:
		h.Log.Error("the companions could not be read for a registration", "name", name, "error", err)
		writeJSON(w, http.StatusInternalServerError, map[string]string{"error": "the registration could not be kept"})
		return
	case own.Name != name:
		h.Log.Warn("a companion token registers another companion's name; refused", "name", name, "own", own.Name)
		writeJSON(w, http.StatusForbidden, map[string]string{"error": "this token belongs to the companion " + own.Name})
		return
	}
	addr := strings.TrimRight(reg.URL, "/")
	// Kept only when Mira reaches it: the companion can show its owner what
	// Mira saw (decision 26). Not retried here: the companion registers again.
	if err := h.ping(r.Context(), addr, reg.Token); err != nil {
		h.Log.Warn("companion not reached", "name", name, "url", addr, "error", err)
		writeJSON(w, http.StatusUnprocessableEntity, map[string]string{"error": "Mira cannot reach " + addr + ": " + err.Error()})
		return
	}
	err = h.Store.PutCompanion(r.Context(), store.Companion{Name: name, Title: reg.Title, URL: addr,
		Token: reg.Token, TokenID: c.TokenID, SkillsPage: reg.SkillsPage, SpeakerURL: speakerURL, SpeakerToken: speakerToken})
	switch {
	case errors.Is(err, store.ErrNotFound):
		// Disconnected on the page between the read above and now.
		h.Log.Warn("a companion was disconnected while it registered; refused", "name", name)
		writeJSON(w, http.StatusForbidden, map[string]string{"error": "this token's companion is no longer registered; pair it anew on Mira's page"})
	case err != nil:
		h.Log.Error("a companion could not be kept", "name", name, "error", err)
		writeJSON(w, http.StatusInternalServerError, map[string]string{"error": "the registration could not be kept"})
	default:
		h.Log.Info("companion registered", "name", name, "url", reg.URL, "token", c.Name, "skills_page", reg.SkillsPage,
			"speaker_id", speakerURL)
		// Mira's Home Assistant goes to the companion; never into the log (decision 31).
		var ans Registered
		if h.HomeAssistant != nil {
			u, t := h.HomeAssistant()
			ans.HomeAssistant = &HomeAssistant{URL: u, Token: t}
		}
		writeJSON(w, http.StatusOK, ans)
		// It is up again: its MCP servers connect now, not at the next
		// retry; the answer does not wait (decision 21).
		if h.Wake != nil {
			go h.Wake(context.WithoutCancel(r.Context()), strings.TrimRight(reg.URL, "/"))
		}
	}
}

// skillsPageProblem says why a skills page is not a path under the companion's page; empty when it is one or there
// is none (decision 29).
func skillsPageProblem(p string) string {
	if p == "" {
		return ""
	}
	bad := utf8.RuneCountInString(p) > maxSkillsPage || strings.HasPrefix(p, "/") || strings.Contains(p, "..")
	if u, err := url.Parse(p); err != nil || u.Scheme != "" || u.Host != "" {
		bad = true
	}
	if bad {
		return fmt.Sprintf("%q is not a path under the companion's page like skills/ (no .., no leading /, no scheme, at most 64 characters)", p)
	}
	return ""
}

// ping calls the companion back at its address with its token (decision 26): nil on a 2xx.
func (h *Handler) ping(ctx context.Context, addr, token string) error {
	// real time: a bound of one call to the companion; no test waits for it
	ctx, cancel := context.WithTimeout(ctx, pingTimeout)
	defer cancel()
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, addr+"/v1/ping", nil)
	if err != nil {
		return err
	}
	req.Header.Set("Authorization", "Bearer "+token)
	resp, err := h.client().Do(req)
	if err != nil {
		return err
	}
	defer resp.Body.Close()
	_, _ = io.Copy(io.Discard, io.LimitReader(resp.Body, 4<<10))
	if resp.StatusCode < 200 || resp.StatusCode > 299 {
		return fmt.Errorf("%s/v1/ping answered %d", addr, resp.StatusCode)
	}
	return nil
}

func (h *Handler) delete(w http.ResponseWriter, r *http.Request) {
	c, ok := companion(r)
	if !ok {
		writeJSON(w, http.StatusForbidden, map[string]string{"error": "only a companion token removes its companion"})
		return
	}
	name := r.PathValue("name")
	own, err := h.Store.CompanionOfToken(r.Context(), c.TokenID)
	switch {
	case errors.Is(err, store.ErrNotFound) || (err == nil && own.Name != name):
		writeJSON(w, http.StatusNotFound, map[string]string{"error": "no companion " + name + " of this token"})
		return
	case err != nil:
		h.Log.Error("the companions could not be read to remove one", "name", name, "error", err)
		writeJSON(w, http.StatusInternalServerError, map[string]string{"error": "the registration could not be removed"})
		return
	}
	// The registration and its token go together (decision 56): a companion that removes itself pairs anew.
	if _, err := h.Tokens.Delete(r.Context(), c.TokenID); err != nil {
		h.Log.Error("a companion could not be removed", "name", name, "error", err)
		writeJSON(w, http.StatusInternalServerError, map[string]string{"error": "the registration could not be removed"})
		return
	}
	h.Log.Info("companion removed by itself, with its token", "name", name)
	w.WriteHeader(http.StatusNoContent)
}

func (h *Handler) reload(w http.ResponseWriter, r *http.Request) {
	// A companion token or the integration's: the access check marks both; anyone else is no caller here.
	c, ok := access.CallerFrom(r.Context())
	if !ok || !c.May(api.SkillsReload) {
		writeJSON(w, http.StatusUnauthorized, map[string]string{"error": "a companion token or the integration's is needed"})
		return
	}
	who := c.Name
	h.Log.Info("skills to be read again: restarting", "asked_by", who)
	// With its length and flushed, the whole answer is with the kernel before the restart ends the process: a
	// chunked answer would lose its end (signals, not a wait).
	b, _ := json.Marshal(Accepted{Restarting: true})
	w.Header().Set("Content-Type", "application/json")
	w.Header().Set("Content-Length", strconv.Itoa(len(b)))
	w.WriteHeader(http.StatusAccepted)
	_, _ = w.Write(b) // a client gone: nothing to do
	if f, ok := w.(http.Flusher); ok {
		f.Flush()
	}
	if h.Restart != nil {
		go h.Restart()
	}
}

// List is the companions as the page sees them.
func (h *Handler) List(ctx context.Context) ([]Companion, error) {
	all, err := h.Store.Companions(ctx)
	if err != nil {
		return nil, err
	}
	out := make([]Companion, 0, len(all))
	for _, c := range all {
		out = append(out, Companion{Name: c.Name, Title: c.Title, SkillsPage: c.SkillsPage})
	}
	return out, nil
}

func (h *Handler) find(ctx context.Context, name string) (store.Companion, bool, error) {
	all, err := h.Store.Companions(ctx)
	if err != nil {
		return store.Companion{}, false, err
	}
	for _, c := range all {
		if c.Name == name {
			return c, true, nil
		}
	}
	return store.Companion{}, false, nil
}

// PassPage serves a companion's page file from <url>/ui/<path> (decision 7): no token, like Mira's own page.
func (h *Handler) PassPage(w http.ResponseWriter, r *http.Request) {
	h.pass(w, r, "/ui/", false)
}

// PassData passes a companion's data call on to <url>/api/<path> with its token (decision 7). The caller is an
// admin: the page's check comes before.
func (h *Handler) PassData(w http.ResponseWriter, r *http.Request) {
	h.pass(w, r, "/api/", true)
}

func (h *Handler) pass(w http.ResponseWriter, r *http.Request, base string, withToken bool) {
	name := r.PathValue("name")
	c, ok, err := h.find(r.Context(), name)
	switch {
	case err != nil:
		h.Log.Error("the companions could not be read", "error", err)
		writeJSON(w, http.StatusInternalServerError, map[string]string{"error": "the companions could not be read"})
		return
	case !ok:
		writeJSON(w, http.StatusNotFound, map[string]string{"error": "no companion " + name})
		return
	}
	target := c.URL + base + r.PathValue("path")
	if r.URL.RawQuery != "" {
		target += "?" + r.URL.RawQuery
	}
	// The 10 s per call are the client's (decision 7).
	req, err := http.NewRequestWithContext(r.Context(), r.Method, target, http.MaxBytesReader(w, r.Body, maxBody))
	if err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": "not a call to pass on: " + err.Error()})
		return
	}
	if ct := r.Header.Get("Content-Type"); ct != "" {
		req.Header.Set("Content-Type", ct)
	}
	if withToken {
		req.Header.Set("Authorization", "Bearer "+c.Token)
	}
	resp, err := h.client().Do(req)
	if err != nil {
		h.Log.Warn("a companion cannot be reached", "name", name, "url", c.URL, "error", err)
		writeJSON(w, http.StatusBadGateway, map[string]string{"error": "companion " + name + " cannot be reached"})
		return
	}
	defer resp.Body.Close()
	if withToken && resp.StatusCode == http.StatusUnauthorized {
		h.Log.Warn("a companion refuses Mira's token", "name", name, "url", c.URL)
		writeJSON(w, http.StatusBadGateway, map[string]string{"error": "companion " + name + " refuses Mira's token"})
		return
	}
	for _, k := range []string{"Content-Type", "Cache-Control"} {
		if v := resp.Header.Get(k); v != "" {
			w.Header().Set(k, v)
		}
	}
	w.WriteHeader(resp.StatusCode)
	if _, err := io.Copy(w, io.LimitReader(resp.Body, maxBody)); err != nil {
		h.Log.Warn("a companion's answer was cut", "name", name, "error", err)
	}
}

func writeJSON(w http.ResponseWriter, status int, v any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	if err := json.NewEncoder(w).Encode(v); err != nil {
		slog.Warn("an answer could not be written", "type", fmt.Sprintf("%T", v), "error", err)
	}
}
