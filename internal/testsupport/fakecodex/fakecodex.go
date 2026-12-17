// Package fakecodex fakes what a subscription's sign-in at OpenAI talks to
// (docs/spec/subscription-sign-in.md): auth.openai.com's device code, code
// exchange and renewal, and ChatGPT's codex endpoint with its model list and
// the streamed Responses API, as checked on 2026-12-17 (C1–C7). Every host
// goes to the one server through Transport.
package fakecodex

import (
	"encoding/base64"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"net/url"
	"strings"
	"sync"
	"time"
)

// RefusedModel is a model the codex endpoint refuses, as OpenAI refuses one
// outside the subscription (C4, plan free).
const RefusedModel = "gpt-locked"

// Call is one function call a step streams.
type Call struct{ Name, Arguments string }

// Step is one answer of the Responses endpoint: text in pieces, then calls.
type Step struct {
	Text  []string
	Calls []Call
	// Incomplete ends the answer with response.incomplete.
	Incomplete bool
}

// Request is one request the server got.
type Request struct {
	Path   string
	Header http.Header
	Body   []byte
}

// Server is the fake. Its exported fields are set before use or under its
// lock through the methods.
type Server struct {
	// AccountID is the account the access tokens name.
	AccountID string
	// ExpiresIn is the life of an access token (OpenAI: 10 days).
	ExpiresIn time.Duration
	// Now is the clock of the tokens' expiry.
	Now func() time.Time

	mu        sync.Mutex
	steps     []Step
	requests  []Request
	pending   int
	expired   bool
	refuse    bool
	down      bool
	renewals  int
	exchanges int
	access    map[string]bool
	refresh   map[string]bool
	n         int
	renewGate chan struct{}
	renewSeen chan struct{}
	srv       *httptest.Server
}

// New starts the fake with the steps the Responses endpoint answers in turn;
// the last repeats.
func New(steps ...Step) *Server {
	s := &Server{AccountID: "acct-1", ExpiresIn: 10 * 24 * time.Hour, Now: time.Now, steps: steps,
		access: map[string]bool{}, refresh: map[string]bool{}}
	mux := http.NewServeMux()
	mux.HandleFunc("POST /api/accounts/deviceauth/usercode", s.usercode)
	mux.HandleFunc("POST /api/accounts/deviceauth/token", s.poll)
	mux.HandleFunc("POST /oauth/token", s.token)
	mux.HandleFunc("GET /backend-api/codex/models", s.models)
	mux.HandleFunc("POST /backend-api/codex/responses", s.responses)
	s.srv = httptest.NewServer(mux)
	return s
}

// Close stops the server.
func (s *Server) Close() { s.srv.Close() }

// Transport sends every request to the fake, whatever host it names.
func (s *Server) Transport() http.RoundTripper { return toFake{s.srv.URL} }

type toFake struct{ base string }

func (t toFake) RoundTrip(r *http.Request) (*http.Response, error) {
	b, _ := url.Parse(t.base)
	r = r.Clone(r.Context())
	r.URL.Scheme, r.URL.Host, r.Host = b.Scheme, b.Host, b.Host
	return http.DefaultTransport.RoundTrip(r)
}

// SetExpiresIn sets the life of the access tokens given from now on.
func (s *Server) SetExpiresIn(d time.Duration) { s.mu.Lock(); s.ExpiresIn = d; s.mu.Unlock() }

// Pending makes the next n polls answer "not yet".
func (s *Server) Pending(n int) { s.mu.Lock(); s.pending = n; s.mu.Unlock() }

// Expire makes the polls answer that the code expired.
func (s *Server) Expire() { s.mu.Lock(); s.expired = true; s.mu.Unlock() }

// RefuseRefresh makes every renewal refused with 400.
func (s *Server) RefuseRefresh() { s.mu.Lock(); s.refuse = true; s.mu.Unlock() }

// Down makes the token address answer 503.
func (s *Server) Down(down bool) { s.mu.Lock(); s.down = down; s.mu.Unlock() }

// HoldRenewals makes every renewal wait until the returned function is
// called; seen gets a value when a renewal arrives.
func (s *Server) HoldRenewals() (release func(), seen <-chan struct{}) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.renewGate, s.renewSeen = make(chan struct{}), make(chan struct{}, 16)
	gate := s.renewGate
	return func() { close(gate) }, s.renewSeen
}

// Renewals is how many renewals the token address answered.
func (s *Server) Renewals() int { s.mu.Lock(); defer s.mu.Unlock(); return s.renewals }

// Exchanges is how many codes were exchanged.
func (s *Server) Exchanges() int { s.mu.Lock(); defer s.mu.Unlock(); return s.exchanges }

// Requests are the requests to the codex endpoint.
func (s *Server) Requests() []Request {
	s.mu.Lock()
	defer s.mu.Unlock()
	return append([]Request(nil), s.requests...)
}

// Tokens makes a signed-in token pair as the code exchange would, for a test
// that starts signed in.
func (s *Server) Tokens() (access, refresh string, expires time.Time) {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.pair()
}

// pair makes a new access and refresh token; under the lock.
func (s *Server) pair() (string, string, time.Time) {
	s.n++
	exp := s.Now().Add(s.ExpiresIn)
	claims, _ := json.Marshal(map[string]any{"exp": exp.Unix(),
		"https://api.openai.com/auth": map[string]any{"chatgpt_account_id": s.AccountID, "chatgpt_plan_type": "plus"}})
	access := "eyJhbGciOiJub25lIn0." + base64.RawURLEncoding.EncodeToString(claims) + "." + fmt.Sprint(s.n)
	refresh := fmt.Sprintf("rt-%d", s.n)
	s.access[access], s.refresh[refresh] = true, true
	return access, refresh, exp
}

func writeJSON(w http.ResponseWriter, status int, v any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(v) // a test's reader sees a broken answer itself
}

func (s *Server) usercode(w http.ResponseWriter, r *http.Request) {
	writeJSON(w, 200, map[string]any{"device_auth_id": "dev-1", "user_code": "ABCD-12345", "interval": "5"})
}

func (s *Server) poll(w http.ResponseWriter, r *http.Request) {
	s.mu.Lock()
	defer s.mu.Unlock()
	switch {
	case s.expired:
		writeJSON(w, 403, map[string]any{"error": map[string]any{"message": "Device authorization code has expired. Please request a new code.",
			"code": "deviceauth_user_code_expired"}})
	case s.pending > 0:
		s.pending--
		writeJSON(w, 403, map[string]any{"error": map[string]any{"message": "pending", "code": "deviceauth_authorization_pending"}})
	default:
		writeJSON(w, 200, map[string]any{"authorization_code": "code-1", "code_verifier": "verifier-1", "code_challenge": "challenge-1"})
	}
}

func (s *Server) token(w http.ResponseWriter, r *http.Request) {
	_ = r.ParseForm() // a form that does not parse has no grant: refused below
	s.mu.Lock()
	if s.down {
		s.mu.Unlock()
		writeJSON(w, 503, map[string]any{"error": "unavailable"})
		return
	}
	switch r.PostForm.Get("grant_type") {
	case "authorization_code":
		defer s.mu.Unlock()
		if r.PostForm.Get("code") != "code-1" || r.PostForm.Get("code_verifier") != "verifier-1" ||
			r.PostForm.Get("redirect_uri") != "https://auth.openai.com/deviceauth/callback" || r.PostForm.Get("client_id") == "" {
			writeJSON(w, 400, map[string]any{"error": "invalid_grant"})
			return
		}
		s.exchanges++
		a, rt, _ := s.pair()
		writeJSON(w, 200, map[string]any{"access_token": a, "refresh_token": rt, "id_token": "id", "expires_in": int(s.ExpiresIn.Seconds())})
	case "refresh_token":
		gate, seen := s.renewGate, s.renewSeen
		s.mu.Unlock()
		if seen != nil {
			seen <- struct{}{}
			<-gate
		}
		s.mu.Lock()
		defer s.mu.Unlock()
		if s.refuse || !s.refresh[r.PostForm.Get("refresh_token")] {
			writeJSON(w, 400, map[string]any{"error": "invalid_grant", "error_description": "refresh token expired"})
			return
		}
		s.renewals++
		a, rt, _ := s.pair()
		writeJSON(w, 200, map[string]any{"access_token": a, "refresh_token": rt, "expires_in": int(s.ExpiresIn.Seconds())})
	default:
		s.mu.Unlock()
		writeJSON(w, 400, map[string]any{"error": "unsupported_grant_type"})
	}
}

// authorized tells whether r carries a current access token; under the lock.
func (s *Server) authorized(r *http.Request) bool {
	tok, ok := strings.CutPrefix(r.Header.Get("Authorization"), "Bearer ")
	return ok && s.access[tok]
}

func (s *Server) models(w http.ResponseWriter, r *http.Request) {
	s.mu.Lock()
	defer s.mu.Unlock()
	if !s.authorized(r) {
		writeJSON(w, 401, map[string]any{"detail": "Unauthorized"})
		return
	}
	if r.URL.Query().Get("client_version") == "" {
		writeJSON(w, 400, map[string]any{"error": map[string]any{"message": "client_version: Field required"}})
		return
	}
	writeJSON(w, 200, map[string]any{"models": []any{map[string]any{"slug": "gpt-6.3-astra", "visibility": "list"},
		map[string]any{"slug": "gpt-6-luna", "visibility": "list"}, map[string]any{"slug": "gpt-5.6-sol", "visibility": "hide"},
		map[string]any{"slug": "codex-auto-review", "visibility": "hide"}}})
}

// Expired makes every access token given so far refused, as one that ran out.
func (s *Server) ExpireAccess() {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.access = map[string]bool{}
}

func (s *Server) responses(w http.ResponseWriter, r *http.Request) {
	body, _ := io.ReadAll(r.Body)
	s.mu.Lock()
	s.requests = append(s.requests, Request{Path: r.URL.Path, Header: r.Header.Clone(), Body: body})
	ok := s.authorized(r)
	var step Step
	if len(s.steps) > 0 {
		step = s.steps[0]
		if len(s.steps) > 1 {
			s.steps = s.steps[1:]
		}
	}
	s.mu.Unlock()
	if !ok {
		writeJSON(w, 401, map[string]any{"detail": "Unauthorized"})
		return
	}
	var req struct {
		Stream bool   `json:"stream"`
		Model  string `json:"model"`
	}
	_ = json.Unmarshal(body, &req) // a body that does not parse has no stream: refused below
	if !req.Stream {
		writeJSON(w, 400, map[string]any{"detail": "Stream must be set to true"})
		return
	}
	if req.Model == RefusedModel {
		writeJSON(w, 400, map[string]any{"detail": "The '" + req.Model + "' model is not supported when using Codex with a ChatGPT account.",
			"error": map[string]any{"code": "model_not_found", "subreason": "model_not_in_accessible_catalog"}})
		return
	}
	w.Header().Set("Content-Type", "text/event-stream")
	send := func(v map[string]any) {
		b, _ := json.Marshal(v)
		_, _ = fmt.Fprintf(w, "event: %s\ndata: %s\n\n", v["type"], b)
	}
	send(map[string]any{"type": "response.created"})
	send(map[string]any{"type": "response.metadata"})
	for _, t := range step.Text {
		send(map[string]any{"type": "response.output_text.delta", "delta": t})
	}
	for i, c := range step.Calls {
		send(map[string]any{"type": "response.function_call_arguments.delta", "delta": c.Arguments})
		send(map[string]any{"type": "response.output_item.done", "item": map[string]any{"type": "function_call",
			"call_id": fmt.Sprintf("call_%d", i+1), "name": c.Name, "arguments": c.Arguments}})
	}
	usage := map[string]any{"input_tokens": 120, "output_tokens": 7, "total_tokens": 127,
		"input_tokens_details": map[string]any{"cached_tokens": 100}, "output_tokens_details": map[string]any{"reasoning_tokens": 3}}
	if step.Incomplete {
		send(map[string]any{"type": "response.incomplete", "response": map[string]any{"id": "resp_1", "model": "gpt-6.3-astra",
			"usage": usage, "incomplete_details": map[string]any{"reason": "max_output_tokens"}}})
		return
	}
	send(map[string]any{"type": "response.completed", "response": map[string]any{"id": "resp_1", "model": "gpt-6.3-astra", "usage": usage}})
}
