// Package signin keeps the subscription sign-ins of models
// (docs/spec/subscription-sign-in.md): the sign-in at OpenAI with a device
// code, the tokens sealed like the secrets file, and their renewal. A model
// with `token: subscription` takes its token from here through Transport.
package signin

import (
	"context"
	"encoding/base64"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"log/slog"
	"net/http"
	"net/url"
	"strconv"
	"strings"
	"sync"
	"time"

	"github.com/miraassist/mira-app/internal/clock"
	"github.com/miraassist/mira-app/internal/config"
	"github.com/miraassist/mira-app/internal/excerpt"
	"github.com/miraassist/mira-app/internal/llm"
	"github.com/miraassist/mira-app/internal/store"
)

const (
	// Issuer is OpenAI's sign-in service.
	Issuer = "https://auth.openai.com"
	// ClientID is Codex's public client id, the only one the device code
	// takes (spec, The sign-in).
	ClientID = "app_EMoamEEZ73f0CkXaXp7hrann"
	// DeviceURL is where the user enters the code.
	DeviceURL = Issuer + "/codex/device"
	// ClientVersion is the version of Codex Mira names when she asks for
	// the subscription's models: the list depends on it (C5). Raised with
	// Codex.
	ClientVersion = "0.178.0"

	// margin renews a token this long before it runs out, as Codex does.
	margin = 5 * time.Minute
	// bound ends a sign-in the user did not finish, as OpenAI's code does.
	bound = 15 * time.Minute
	// callTimeout bounds each call to the sign-in service.
	callTimeout = 30 * time.Second
)

// The states of a model's sign-in, as the page shows them.
const (
	StateNone     = "none"
	StateWaiting  = "waiting"
	StateSignedIn = "signed_in"
	StateFailed   = "failed"
	// StateExpired: the renewal was refused; signing in again helps.
	StateExpired = "expired"
)

// Token is a sign-in as Mira keeps it.
type Token struct {
	Access    string    `json:"access"`
	Refresh   string    `json:"refresh"`
	AccountID string    `json:"account_id"`
	Expiry    time.Time `json:"expiry"`
}

// Status is what the page shows of a model's sign-in.
type Status struct {
	State string `json:"state"`
	// Code and URL while waiting: what the user enters where.
	Code string `json:"code,omitempty"`
	URL  string `json:"url,omitempty"`
	// Error is why a sign-in failed or expired.
	Error string `json:"error,omitempty"`
}

// Options configure a Manager.
type Options struct {
	Store   *store.Store
	Secrets config.Secrets
	// HTTP talks to the sign-in service; a client without a bound of its own
	// gets callTimeout per call.
	HTTP  *http.Client
	Clock clock.Clock
	Log   *slog.Logger
	// OnChange runs after a model was signed in, signed out or its sign-in
	// expired; it must not block.
	OnChange func(model string)
}

// Manager holds the sign-ins of the models with `token: subscription`.
type Manager struct {
	st       *store.Store
	sec      config.Secrets
	http     *http.Client
	clk      clock.Clock
	log      *slog.Logger
	onChange func(string)

	// renew lets one renewal run at a time: OpenAI replaces the refresh
	// token at every renewal (decision 6).
	renew sync.Mutex

	mu      sync.Mutex
	tokens  map[string]Token
	expired map[string]string // the reason, for the page
	flows   map[string]*flow
	wg      sync.WaitGroup
	closed  bool
}

type flow struct {
	cancel context.CancelFunc
	status Status
}

// New reads the stored sign-ins of models. One that cannot be opened (sealed
// with another key) counts as none, and the log says why.
func New(ctx context.Context, o Options, models []string) *Manager {
	m := &Manager{st: o.Store, sec: o.Secrets, http: o.HTTP, clk: clock.Or(o.Clock), log: o.Log, onChange: o.OnChange,
		tokens: map[string]Token{}, expired: map[string]string{}, flows: map[string]*flow{}}
	if m.http == nil {
		m.http = &http.Client{Timeout: callTimeout}
	}
	if m.log == nil {
		m.log = slog.Default()
	}
	for _, model := range models {
		raw, err := m.st.GetSignIn(ctx, model)
		if errors.Is(err, store.ErrNotFound) {
			continue
		}
		if err != nil {
			m.log.Error("sign-in: the stored sign-in could not be read; the model counts as not signed in", "model", model, "error", err)
			continue
		}
		plain, err := m.sec.Open(raw)
		var t Token
		if err == nil {
			err = json.Unmarshal([]byte(plain), &t)
		}
		if err != nil {
			m.log.Error("sign-in: the stored sign-in could not be opened (another MIRA_SECRET_KEY?); the model counts as not signed in",
				"model", model, "error", err)
			continue
		}
		m.tokens[model] = t
	}
	return m
}

// Close ends the sign-ins that wait and waits for them.
func (m *Manager) Close() {
	m.mu.Lock()
	m.closed = true
	for _, f := range m.flows {
		f.cancel()
	}
	m.mu.Unlock()
	m.wg.Wait()
}

// Status is the model's sign-in as the page shows it.
func (m *Manager) Status(model string) Status {
	m.mu.Lock()
	defer m.mu.Unlock()
	if f := m.flows[model]; f != nil && f.status.State != StateSignedIn {
		return f.status
	}
	if _, ok := m.tokens[model]; ok {
		return Status{State: StateSignedIn}
	}
	if why, ok := m.expired[model]; ok {
		return Status{State: StateExpired, Error: why}
	}
	return Status{State: StateNone}
}

// Start begins a sign-in for model: it asks OpenAI for a code and returns
// it; a goroutine then waits for the user. A sign-in already waiting for the
// model ends first.
func (m *Manager) Start(ctx context.Context, model string) (Status, error) {
	var uc struct {
		DeviceAuthID string          `json:"device_auth_id"`
		UserCode     string          `json:"user_code"`
		Interval     json.RawMessage `json:"interval"`
	}
	status, body, err := m.post(ctx, Issuer+"/api/accounts/deviceauth/usercode", "application/json",
		`{"client_id":"`+ClientID+`"}`)
	if err == nil && status != http.StatusOK {
		err = fmt.Errorf("OpenAI answered %d: %s", status, excerpt.Bytes(body))
	}
	if err == nil {
		if err = json.Unmarshal(body, &uc); err == nil && (uc.DeviceAuthID == "" || uc.UserCode == "") {
			err = fmt.Errorf("no code in OpenAI's answer: %s", excerpt.Bytes(body))
		}
	}
	if err != nil {
		m.log.Warn("sign-in: no code from OpenAI; the sign-in does not start", "model", model, "error", err)
		return Status{}, fmt.Errorf("sign-in at OpenAI: %w", err)
	}
	interval := 5 * time.Second
	if n, err := strconv.Atoi(strings.Trim(string(uc.Interval), `"`)); err == nil && n > 0 {
		interval = time.Duration(n) * time.Second
	}

	m.mu.Lock()
	defer m.mu.Unlock()
	if m.closed {
		return Status{}, errors.New("sign-in: the service is stopping")
	}
	if old := m.flows[model]; old != nil {
		old.cancel()
	}
	fctx, cancel := context.WithCancel(context.Background())
	f := &flow{cancel: cancel, status: Status{State: StateWaiting, Code: uc.UserCode, URL: DeviceURL}}
	m.flows[model] = f
	m.wg.Add(1)
	go func() {
		defer m.wg.Done()
		m.wait(fctx, model, f, uc.DeviceAuthID, uc.UserCode, interval)
	}()
	m.log.Info("sign-in: started, waiting for the user", "model", model)
	return f.status, nil
}

// wait asks OpenAI every interval whether the user signed in, at most bound
// long: the device code has no other signal (decision 5).
func (m *Manager) wait(ctx context.Context, model string, f *flow, deviceID, userCode string, interval time.Duration) {
	deadline := m.clk.Now().Add(bound)
	poll, _ := json.Marshal(map[string]string{"device_auth_id": deviceID, "user_code": userCode})
	for {
		t := m.clk.NewTimer(interval)
		select {
		case <-ctx.Done():
			t.Stop()
			m.log.Info("sign-in: ended before the user signed in", "model", model)
			return
		case <-t.C():
		}
		status, body, err := m.post(ctx, Issuer+"/api/accounts/deviceauth/token", "application/json", string(poll))
		switch {
		case ctx.Err() != nil:
			m.log.Info("sign-in: ended before the user signed in", "model", model)
			return
		case err != nil:
			// A lost connection is asked again at the next interval, within
			// the bound.
			m.log.Warn("sign-in: OpenAI could not be asked; asking again", "model", model, "error", err)
		case status == http.StatusOK:
			m.exchange(ctx, model, f, body)
			return
		case (status == http.StatusForbidden || status == http.StatusNotFound) && !strings.Contains(string(body), "deviceauth_user_code_expired"):
			// not yet
		default:
			m.fail(model, f, fmt.Errorf("OpenAI answered %d: %s", status, excerpt.Bytes(body)))
			return
		}
		if !m.clk.Now().Before(deadline) {
			m.fail(model, f, errors.New("the user did not sign in within 15 minutes"))
			return
		}
	}
}

// exchange trades the code of a finished sign-in for the tokens.
func (m *Manager) exchange(ctx context.Context, model string, f *flow, body []byte) {
	var code struct {
		AuthorizationCode string `json:"authorization_code"`
		CodeVerifier      string `json:"code_verifier"`
	}
	if err := json.Unmarshal(body, &code); err != nil || code.AuthorizationCode == "" {
		m.fail(model, f, fmt.Errorf("no code in OpenAI's answer: %s", excerpt.Bytes(body)))
		return
	}
	form := url.Values{"grant_type": {"authorization_code"}, "code": {code.AuthorizationCode},
		"redirect_uri": {Issuer + "/deviceauth/callback"}, "client_id": {ClientID}, "code_verifier": {code.CodeVerifier}}
	t, err := m.tokenCall(ctx, form)
	if err != nil {
		m.fail(model, f, err)
		return
	}
	m.mu.Lock()
	if m.flows[model] != f {
		m.mu.Unlock()
		return // a newer sign-in took its place
	}
	err = m.save(ctx, model, t)
	if err == nil {
		delete(m.expired, model)
		f.status = Status{State: StateSignedIn}
		delete(m.flows, model)
	}
	m.mu.Unlock()
	if err != nil {
		m.fail(model, f, fmt.Errorf("store the sign-in: %w", err))
		return
	}
	m.log.Info("sign-in: signed in", "model", model)
	m.changed(model)
}

// fail ends a sign-in with its reason, for the page and the log.
func (m *Manager) fail(model string, f *flow, err error) {
	m.mu.Lock()
	if m.flows[model] == f {
		f.status = Status{State: StateFailed, Error: err.Error()}
	}
	m.mu.Unlock()
	m.log.Warn("sign-in: failed", "model", model, "error", err)
}

// tokenCall posts form to OpenAI's token address and reads the tokens. A
// status of 400 or 401 is a *refusal.
func (m *Manager) tokenCall(ctx context.Context, form url.Values) (Token, error) {
	status, body, err := m.post(ctx, Issuer+"/oauth/token", "application/x-www-form-urlencoded", form.Encode())
	if err != nil {
		return Token{}, err
	}
	if status != http.StatusOK {
		e := fmt.Errorf("OpenAI answered %d: %s", status, excerpt.Bytes(body))
		if status == http.StatusBadRequest || status == http.StatusUnauthorized {
			return Token{}, &refusal{e}
		}
		return Token{}, e
	}
	var tr struct {
		AccessToken  string `json:"access_token"`
		RefreshToken string `json:"refresh_token"`
		ExpiresIn    int    `json:"expires_in"`
	}
	if err := json.Unmarshal(body, &tr); err != nil || tr.AccessToken == "" || tr.RefreshToken == "" {
		// The answer holds tokens: only its form is named.
		return Token{}, fmt.Errorf("OpenAI's token answer has no access and refresh token (%d bytes)", len(body))
	}
	account := accountID(tr.AccessToken)
	if account == "" {
		return Token{}, errors.New("OpenAI's access token names no ChatGPT account")
	}
	return Token{Access: tr.AccessToken, Refresh: tr.RefreshToken, AccountID: account,
		Expiry: m.clk.Now().Add(time.Duration(tr.ExpiresIn) * time.Second)}, nil
}

type refusal struct{ error }

func (r *refusal) Unwrap() error { return r.error }

// accountID reads the ChatGPT account from an access token's claims.
func accountID(jwt string) string {
	parts := strings.Split(jwt, ".")
	if len(parts) < 2 {
		return ""
	}
	raw, err := base64.RawURLEncoding.DecodeString(parts[1])
	if err != nil {
		return ""
	}
	var claims struct {
		Auth struct {
			Account string `json:"chatgpt_account_id"`
		} `json:"https://api.openai.com/auth"`
	}
	if json.Unmarshal(raw, &claims) != nil {
		return ""
	}
	return claims.Auth.Account
}

func (m *Manager) post(ctx context.Context, u, contentType, body string) (int, []byte, error) {
	ctx, cancel := context.WithTimeout(ctx, callTimeout) // real time: bounds one call to OpenAI
	defer cancel()
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, u, strings.NewReader(body))
	if err != nil {
		return 0, nil, err
	}
	req.Header.Set("Content-Type", contentType)
	resp, err := m.http.Do(req)
	if err != nil {
		return 0, nil, err
	}
	defer resp.Body.Close()
	raw, err := io.ReadAll(io.LimitReader(resp.Body, 1<<20))
	if err != nil {
		return 0, nil, fmt.Errorf("read OpenAI's answer: %w", err)
	}
	return resp.StatusCode, raw, nil
}

// Token is the model's current access token and account, renewed first when
// it runs out within the margin. A *llm.SignInError when there is none.
func (m *Manager) Token(ctx context.Context, model string) (Token, error) {
	return m.token(ctx, model, "")
}

// Renew is for a token the model refused although it should be valid: it
// renews once, unless another call did so since stale was handed out.
func (m *Manager) Renew(ctx context.Context, model, stale string) (Token, error) {
	return m.token(ctx, model, stale)
}

func (m *Manager) token(ctx context.Context, model, stale string) (Token, error) {
	m.renew.Lock()
	defer m.renew.Unlock()
	m.mu.Lock()
	t, ok := m.tokens[model]
	why, expired := m.expired[model]
	m.mu.Unlock()
	if !ok {
		if expired {
			return Token{}, &llm.SignInError{Model: model, Expired: true, Err: errors.New(why)}
		}
		return Token{}, &llm.SignInError{Model: model}
	}
	due := !m.clk.Now().Add(margin).Before(t.Expiry)
	if !due && (stale == "" || stale != t.Access) {
		return t, nil
	}
	form := url.Values{"grant_type": {"refresh_token"}, "refresh_token": {t.Refresh}, "client_id": {ClientID}}
	nt, err := m.tokenCall(ctx, form)
	var refused *refusal
	switch {
	case errors.As(err, &refused):
		m.log.Warn("sign-in: OpenAI refused the renewal; the model is signed out", "model", model, "error", err)
		m.mu.Lock()
		delete(m.tokens, model)
		m.expired[model] = err.Error()
		m.mu.Unlock()
		if derr := m.st.DeleteSignIn(ctx, model); derr != nil {
			m.log.Error("sign-in: the refused sign-in could not be deleted; it is not used", "model", model, "error", derr)
		}
		m.changed(model)
		return Token{}, &llm.SignInError{Model: model, Expired: true, Err: err}
	case err != nil:
		// The caller's call fails with it; the tokens stay for the next.
		return Token{}, fmt.Errorf("renew the sign-in of model %s: %w", model, err)
	}
	m.mu.Lock()
	err = m.save(ctx, model, nt)
	m.mu.Unlock()
	if err != nil {
		// The old refresh token may be spent: the new one is kept in memory
		// so the next call has it, and the log says the store failed.
		m.log.Error("sign-in: the renewed sign-in could not be stored; kept until the restart", "model", model, "error", err)
	}
	m.log.Info("sign-in: renewed", "model", model)
	return nt, nil
}

// save writes a sign-in sealed and keeps it; m.mu is held. The token is kept
// in memory even when the store fails.
func (m *Manager) save(ctx context.Context, model string, t Token) error {
	m.tokens[model] = t
	raw, err := json.Marshal(t)
	if err != nil {
		return err
	}
	sealed, err := m.sec.Seal(string(raw))
	if err != nil {
		return err
	}
	return m.st.SetSignIn(ctx, model, sealed)
}

// SignOut deletes the model's sign-in and ends one that waits.
func (m *Manager) SignOut(ctx context.Context, model string) error {
	m.mu.Lock()
	if f := m.flows[model]; f != nil {
		f.cancel()
		delete(m.flows, model)
	}
	delete(m.tokens, model)
	delete(m.expired, model)
	m.mu.Unlock()
	if err := m.st.DeleteSignIn(ctx, model); err != nil {
		return fmt.Errorf("sign out model %s: %w", model, err)
	}
	m.log.Info("sign-in: signed out", "model", model)
	m.changed(model)
	return nil
}

// Rename moves a model's sign-in to its new name.
func (m *Manager) Rename(ctx context.Context, from, to string) error {
	if err := m.st.RenameSignIn(ctx, from, to); err != nil {
		return fmt.Errorf("move the sign-in of model %s to %s: %w", from, to, err)
	}
	m.mu.Lock()
	defer m.mu.Unlock()
	if t, ok := m.tokens[from]; ok {
		m.tokens[to] = t
		delete(m.tokens, from)
	}
	return nil
}

func (m *Manager) changed(model string) {
	if m.onChange != nil {
		m.onChange(model)
	}
}

// Transport puts the model's token on its calls to the codex endpoint, and
// on no other; a call the endpoint answers with 401 is renewed and repeated
// once (spec, Renewing and using).
func (m *Manager) Transport(model string, next http.RoundTripper) http.RoundTripper {
	if next == nil {
		next = m.http.Transport // the manager's own way out, also in tests
	}
	if next == nil {
		next = http.DefaultTransport
	}
	return &transport{m: m, model: model, next: next}
}

type transport struct {
	m     *Manager
	model string
	next  http.RoundTripper
}

func (t *transport) RoundTrip(r *http.Request) (*http.Response, error) {
	if !strings.HasPrefix(r.URL.String(), llm.CodexEndpoint+"/") {
		return nil, fmt.Errorf("the sign-in of model %s does not go to %s", t.model, r.URL.Redacted())
	}
	tok, err := t.m.Token(r.Context(), t.model)
	if err != nil {
		return nil, err
	}
	resp, err := t.next.RoundTrip(withToken(r, tok))
	if err != nil || resp.StatusCode != http.StatusUnauthorized {
		return resp, err
	}
	fresh, rerr := t.m.Renew(r.Context(), t.model, tok.Access)
	if rerr != nil {
		t.m.log.Warn("sign-in: a 401 could not be renewed; the 401 stands", "model", t.model, "error", rerr)
		return resp, nil
	}
	again := withToken(r, fresh)
	if r.GetBody != nil {
		body, err := r.GetBody()
		if err != nil {
			t.m.log.Warn("sign-in: a 401's call cannot be repeated, its body cannot be read again; the 401 stands",
				"model", t.model, "error", err)
			return resp, nil
		}
		again.Body = body
	}
	resp.Body.Close()
	return t.next.RoundTrip(again)
}

func withToken(r *http.Request, t Token) *http.Request {
	c := r.Clone(r.Context())
	c.Header.Set("Authorization", "Bearer "+t.Access)
	c.Header.Set("ChatGPT-Account-Id", t.AccountID)
	return c
}

// Models asks the codex endpoint for the subscription's models, those OpenAI
// hides (visibility hide, Codex's review model among them) left out (spec,
// The model list).
func (m *Manager) Models(ctx context.Context, model string) ([]string, error) {
	hc := &http.Client{Transport: m.Transport(model, nil), Timeout: callTimeout}
	ctx, cancel := context.WithTimeout(ctx, callTimeout) // real time: bounds the page's question
	defer cancel()
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, llm.CodexEndpoint+"/models?client_version="+ClientVersion, nil)
	if err != nil {
		return nil, err
	}
	resp, err := hc.Do(req)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()
	raw, err := io.ReadAll(io.LimitReader(resp.Body, 1<<20))
	if err != nil {
		return nil, fmt.Errorf("read the model list: %w", err)
	}
	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("the model list: %d %s", resp.StatusCode, excerpt.Bytes(raw))
	}
	var list struct {
		Models []struct {
			Slug       string `json:"slug"`
			Visibility string `json:"visibility"`
		} `json:"models"`
	}
	if err := json.Unmarshal(raw, &list); err != nil {
		return nil, fmt.Errorf("read the model list: %w (%s)", err, excerpt.Bytes(raw))
	}
	var out []string
	for _, x := range list.Models {
		if x.Slug != "" && x.Visibility != "hide" {
			out = append(out, x.Slug)
		}
	}
	return out, nil
}
