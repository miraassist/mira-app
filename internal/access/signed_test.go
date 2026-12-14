package access

import (
	"bytes"
	"context"
	"crypto/ed25519"
	"crypto/rand"
	"crypto/sha256"
	"encoding/base64"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"
)

// signer makes signed calls as the integration does
// (docs/spec/permissions.md, The signed call).
type signer struct {
	priv ed25519.PrivateKey
	pub  ed25519.PublicKey
	now  func() time.Time
	n    int
}

func newSigner(t *testing.T, now func() time.Time) *signer {
	t.Helper()
	pub, priv, err := ed25519.GenerateKey(rand.Reader)
	if err != nil {
		t.Fatal(err)
	}
	return &signer{priv: priv, pub: pub, now: now}
}

func (s *signer) publicKey() string { return base64.RawURLEncoding.EncodeToString(s.pub) }

// jwt is a JWT for method, path and body, for f; edit may change the
// claims before they are signed.
func (s *signer) jwt(method, path string, body []byte, f For, edit func(*callClaims)) string {
	s.n++
	sum := sha256.Sum256(body)
	now := s.now()
	c := callClaims{Iss: "entry", Iat: now.Unix(), Exp: now.Add(60 * time.Second).Unix(), Jti: "j" + string(rune('a'+s.n)) + now.String(),
		Htm: method, Htu: path, Bh: base64.RawURLEncoding.EncodeToString(sum[:]), For: f}
	if edit != nil {
		edit(&c)
	}
	h := callHeader{Alg: "EdDSA", Typ: callType, Kid: KeyID(s.pub), JWK: &jwk{Kty: "OKP", Crv: "Ed25519", X: s.publicKey()}}
	hb, _ := json.Marshal(h)
	cb, _ := json.Marshal(c)
	in := base64.RawURLEncoding.EncodeToString(hb) + "." + base64.RawURLEncoding.EncodeToString(cb)
	return in + "." + base64.RawURLEncoding.EncodeToString(ed25519.Sign(s.priv, []byte(in)))
}

// users is Home Assistant's users for the tests: id → admin.
type users map[string]bool

func (u users) Admin(_ context.Context, id string) (bool, bool) {
	admin, ok := u[id]
	return admin, ok
}

// signedCall sends one call with the integration's token and jwt.
func signedCall(k *Keeper, method, path, body, jwt string) (*httptest.ResponseRecorder, *seen) {
	s := &seen{}
	h := k.Check(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		s.called = true
		s.caller, _ = CallerFrom(r.Context())
		var b bytes.Buffer
		_, _ = b.ReadFrom(r.Body)
		s.auth = b.String() // the body as the handler got it
		w.WriteHeader(http.StatusOK)
	}))
	req := httptest.NewRequest(method, path, strings.NewReader(body))
	req.Header.Set("Authorization", "Bearer "+integrationToken)
	if jwt != "" {
		req.Header.Set(HeaderCall, jwt)
	}
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, req)
	return rec, s
}

func pinnedKeeper(t *testing.T) (*Keeper, *signer, *bytes.Buffer) {
	t.Helper()
	k, st, logs := newKeeper(t)
	s := newSigner(t, st.Now)
	if err := k.PinIntegrationKey(context.Background(), s.publicKey()); err != nil {
		t.Fatal(err)
	}
	k.SetUsers(users{"anna": true, "ben": false})
	return k, s, logs
}

// PM-10 A signed call is checked against the pinned key
func TestPM10_ASignedCallIsCheckedAgainstThePinnedKey(t *testing.T) {
	// Given a service with the integration's public key pinned
	k, s, _ := pinnedKeeper(t)
	body := `{"text":"hallo"}`
	// When a call comes with a JWT signed by that key for its method, path and body
	rec, got := signedCall(k, http.MethodPost, "/v1/messages", body, s.jwt(http.MethodPost, "/v1/messages", []byte(body), For{Automation: true}, nil))
	// Then it is answered with the roles of its for
	if rec.Code != http.StatusOK || !got.caller.Has(RoleAutomation) || !got.caller.For.Automation || got.auth != body {
		t.Fatalf("%d %s, caller %+v, body %q", rec.Code, rec.Body, got.caller, got.auth)
	}
}

// PM-11 A JWT is good for one call only
func TestPM11_AJWTIsGoodForOneCallOnly(t *testing.T) {
	// Given a JWT made for POST /v1/generate with a body
	k, s, _ := pinnedKeeper(t)
	body := `{"model":"main","instructions":"x"}`
	jwt := s.jwt(http.MethodPost, "/v1/generate", []byte(body), For{Automation: true}, nil)
	expired := s.jwt(http.MethodPost, "/v1/generate", []byte(body), For{Automation: true}, func(c *callClaims) {
		c.Iat, c.Exp = c.Iat-120, c.Exp-120
	})
	// When it comes with another path, another body, after its exp, or a second time
	cases := []struct{ name, method, path, body, jwt, want string }{
		{"path", http.MethodPost, "/v1/evaluate", body, jwt, "not this call"},
		{"body", http.MethodPost, "/v1/generate", `{"model":"smart"}`, jwt, "another body"},
		{"exp", http.MethodPost, "/v1/generate", body, expired, "expired"},
	}
	for _, c := range cases {
		rec, got := signedCall(k, c.method, c.path, c.body, c.jwt)
		// Then each is 401 saying what failed, without the token or the JWT
		if rec.Code != http.StatusUnauthorized || got.called || !strings.Contains(rec.Body.String(), c.want) ||
			strings.Contains(rec.Body.String(), integrationToken) || strings.Contains(rec.Body.String(), c.jwt) {
			t.Errorf("%s: %d %s", c.name, rec.Code, rec.Body)
		}
	}
	if rec, _ := signedCall(k, http.MethodPost, "/v1/generate", body, jwt); rec.Code != http.StatusOK {
		t.Fatalf("the call it was made for: %d %s", rec.Code, rec.Body)
	}
	if rec, _ := signedCall(k, http.MethodPost, "/v1/generate", body, jwt); rec.Code != http.StatusUnauthorized ||
		!strings.Contains(rec.Body.String(), "used before") {
		t.Errorf("a second time: %d %s", rec.Code, rec.Body)
	}
}

// PM-12 A JWT from another key is refused
func TestPM12_AJWTFromAnotherKeyIsRefused(t *testing.T) {
	// Given a JWT signed by a key that is not pinned
	k, s, logs := pinnedKeeper(t)
	other := newSigner(t, s.now)
	// When it comes with the integration's token
	rec, got := signedCall(k, http.MethodGet, "/v1/status", "", other.jwt(http.MethodGet, "/v1/status", nil, For{Integration: true}, nil))
	// Then it is 401, and a log line names the route and the key's id
	if rec.Code != http.StatusUnauthorized || got.called || !strings.Contains(rec.Body.String(), errAnotherKey) {
		t.Fatalf("%d %s", rec.Code, rec.Body)
	}
	if !strings.Contains(logs.String(), "path=/v1/status") || !strings.Contains(logs.String(), "kid="+KeyID(other.pub)) {
		t.Fatalf("log:\n%s", logs)
	}
}

// PM-20 Admin or not is asked of Home Assistant
func TestPM20_AdminOrNotIsAskedOfHomeAssistant(t *testing.T) {
	// Given Home Assistant's users with an admin anna and a user ben who is no admin
	k, s, _ := pinnedKeeper(t)
	// When signed calls come for anna and for ben
	_, a := signedCall(k, http.MethodGet, "/v1/ui/memory", "", s.jwt(http.MethodGet, "/v1/ui/memory", nil, For{User: "anna"}, nil))
	_, b := signedCall(k, http.MethodGet, "/v1/ui/memory", "", s.jwt(http.MethodGet, "/v1/ui/memory", nil, For{User: "ben"}, nil))
	// Then anna's has the role admin, ben's the role user, and ben's PUT /v1/ui/edit/models/x is 403 naming config.edit
	if !a.caller.Has(RoleAdmin) || !b.caller.Has(RoleUser) {
		t.Fatalf("anna %+v, ben %+v", a.caller, b.caller)
	}
	rec, got := signedCall(k, http.MethodPut, "/v1/ui/edit/models/x", "", s.jwt(http.MethodPut, "/v1/ui/edit/models/x", nil, For{User: "ben"}, nil))
	if rec.Code != http.StatusForbidden || got.called || !strings.Contains(rec.Body.String(), "config.edit") {
		t.Fatalf("ben edits: %d %s", rec.Code, rec.Body)
	}
}

// PM-21 A call without a user is an automation's
func TestPM21_ACallWithoutAUserIsAnAutomations(t *testing.T) {
	// Given a signed call whose for is automation
	k, s, _ := pinnedKeeper(t)
	// When it calls POST /v1/messages and PUT /v1/ui/config
	msg, _ := signedCall(k, http.MethodPost, "/v1/messages", "", s.jwt(http.MethodPost, "/v1/messages", nil, For{Automation: true}, nil))
	cfg, _ := signedCall(k, http.MethodPut, "/v1/ui/config", "", s.jwt(http.MethodPut, "/v1/ui/config", nil, For{Automation: true}, nil))
	// Then the first is answered, the second is 403 naming config.edit
	if msg.Code != http.StatusOK || cfg.Code != http.StatusForbidden || !strings.Contains(cfg.Body.String(), "config.edit") {
		t.Fatalf("messages %d, config %d %s", msg.Code, cfg.Code, cfg.Body)
	}
}

// PM-22 A turn at a satellite has the role voice
func TestPM22_ATurnAtASatelliteHasTheRoleVoice(t *testing.T) {
	// Given a signed call for the satellite assist_satellite.kueche
	k, s, _ := pinnedKeeper(t)
	f := For{Satellite: "assist_satellite.kueche", Device: "d1"}
	// When it calls POST /v1/conversation and POST /v1/messages
	turn, _ := signedCall(k, http.MethodPost, "/v1/conversation", "", s.jwt(http.MethodPost, "/v1/conversation", nil, f, nil))
	msg, _ := signedCall(k, http.MethodPost, "/v1/messages", "", s.jwt(http.MethodPost, "/v1/messages", nil, f, nil))
	// Then the turn is answered, the message is 403
	if turn.Code != http.StatusOK || msg.Code != http.StatusForbidden {
		t.Fatalf("turn %d, message %d", turn.Code, msg.Code)
	}
}

// PM-23 An unknown user is refused
func TestPM23_AnUnknownUserIsRefused(t *testing.T) {
	// Given a signed call for a user Home Assistant does not list, also after reading its users again
	k, s, _ := pinnedKeeper(t)
	// When it comes
	rec, got := signedCall(k, http.MethodPost, "/v1/conversation", "", s.jwt(http.MethodPost, "/v1/conversation", nil, For{User: "mallory"}, nil))
	// Then it is 403 saying the user is not known
	if rec.Code != http.StatusForbidden || got.called || !strings.Contains(rec.Body.String(), errUnknownHAUser) {
		t.Fatalf("%d %s", rec.Code, rec.Body)
	}
}

// PM-30 Stage 1 takes a call with only the token
func TestPM30_Stage1TakesACallWithOnlyTheToken(t *testing.T) {
	// Given a service without a pinned key
	k, _, logs := newKeeper(t)
	// When the integration calls with only its token
	rec, got := signedCall(k, http.MethodPut, "/v1/ui/config", "", "")
	signedCall(k, http.MethodGet, "/v1/status", "", "")
	// Then the call is answered as today, with the role admin, and one log line per start says the integration does not sign yet
	if rec.Code != http.StatusOK || !got.caller.Has(RoleAdmin) {
		t.Fatalf("%d, caller %+v", rec.Code, got.caller)
	}
	if n := strings.Count(logs.String(), "does not sign its calls yet"); n != 1 {
		t.Fatalf("%d log lines:\n%s", n, logs)
	}
}

// PM-31 An integration paired before pins its key on first use
func TestPM31_AnIntegrationPairedBeforePinsItsKeyOnFirstUse(t *testing.T) {
	// Given a service without a pinned key
	k, st, _ := newKeeper(t)
	s := newSigner(t, st.Now)
	// When the first call with a public key and a JWT comes with the integration's token
	rec, _ := signedCall(k, http.MethodGet, "/v1/status", "", s.jwt(http.MethodGet, "/v1/status", nil, For{Integration: true}, nil))
	// Then the key is pinned, and a later call with another key is refused
	if rec.Code != http.StatusOK || !k.HasIntegrationKey(context.Background()) {
		t.Fatalf("%d %s, pinned %v", rec.Code, rec.Body, k.HasIntegrationKey(context.Background()))
	}
	other := newSigner(t, st.Now)
	if rec, _ := signedCall(k, http.MethodGet, "/v1/status", "", other.jwt(http.MethodGet, "/v1/status", nil, For{Integration: true}, nil)); rec.Code != http.StatusUnauthorized {
		t.Fatalf("another key: %d", rec.Code)
	}
}

// PM-35 A second key on first use is refused
func TestPM35_ASecondKeyOnFirstUseIsRefused(t *testing.T) {
	// Given a service with the integration's key pinned
	k, s, logs := pinnedKeeper(t)
	other := newSigner(t, s.now)
	// When a call with another key comes with the integration's token
	rec, _ := signedCall(k, http.MethodPost, "/v1/messages", "", other.jwt(http.MethodPost, "/v1/messages", nil, For{Automation: true}, nil))
	// Then it is 401 "another key is pinned: pair again", and a log line names the key's id
	if rec.Code != http.StatusUnauthorized || !strings.Contains(rec.Body.String(), "another key is pinned: pair again") ||
		!strings.Contains(logs.String(), KeyID(other.pub)) {
		t.Fatalf("%d %s\n%s", rec.Code, rec.Body, logs)
	}
}

// The integration names a key as the service does (the integration's
// tests/ha/test_signing.py, the same fixed key: the seed 0..31).
func TestKeyIDIsTheIntegrations(t *testing.T) {
	seed := make([]byte, ed25519.SeedSize)
	for i := range seed {
		seed[i] = byte(i)
	}
	pub := ed25519.NewKeyFromSeed(seed).Public().(ed25519.PublicKey)
	if got := KeyID(pub); got != "Vkdap1RjR0wChd9d" {
		t.Fatalf("KeyID %s", got)
	}
}

// PM-32 Once a key is pinned, the token alone is refused
func TestPM32_OnceAKeyIsPinnedTheTokenAloneIsRefused(t *testing.T) {
	// Given a service with a pinned key
	k, _, logs := pinnedKeeper(t)
	// When a call comes with only the integration's token
	rec, got := signedCall(k, http.MethodGet, "/v1/status", "", "")
	// Then it is 401 "this service expects signed calls"
	if rec.Code != http.StatusUnauthorized || got.called || !strings.Contains(rec.Body.String(), errSignedCallsOnly) {
		t.Fatalf("%d %s", rec.Code, rec.Body)
	}
	if !strings.Contains(logs.String(), "its key is pinned") {
		t.Fatalf("log:\n%s", logs)
	}
}

// PM-36 The health is answered without a signature
func TestPM36_TheHealthIsAnsweredWithoutASignature(t *testing.T) {
	// Given a service with a pinned key
	k, _, logs := pinnedKeeper(t)
	// When GET /v1/health comes with only the integration's token
	for range 2 {
		rec, got := signedCall(k, http.MethodGet, "/v1/health", "", "")
		// Then it is answered
		if rec.Code != http.StatusOK || !got.called || !got.caller.Has(RoleIntegration) {
			t.Fatalf("%d %s, caller %+v", rec.Code, rec.Body, got.caller)
		}
	}
	// and one log line per start says the integration reads the health without signing
	if n := strings.Count(logs.String(), "reads the health without signing"); n != 1 {
		t.Fatalf("%d log lines:\n%s", n, logs)
	}
	// Every other call with only the token stays refused (PM-32).
	if rec, got := signedCall(k, http.MethodPost, "/v1/health", "", ""); rec.Code != http.StatusUnauthorized || got.called {
		t.Fatalf("POST /v1/health: %d %s", rec.Code, rec.Body)
	}
}

// PM-60 The page's user comes from the JWT
func TestPM60_ThePagesUserComesFromTheJWT(t *testing.T) {
	// Given a signed page call for ben, who is no admin, with X-Mira-HA-Admin: 1
	k, s, _ := pinnedKeeper(t)
	h := k.Check(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("X-Seen-User", r.Header.Get(headerHAUser))
		w.Header().Set("X-Seen-Admin", r.Header.Get(headerHAAdmin))
	}))
	call := func(method, path string) *httptest.ResponseRecorder {
		req := httptest.NewRequest(method, path, nil)
		req.Header.Set("Authorization", "Bearer "+integrationToken)
		req.Header.Set(headerHAUser, "anna")
		req.Header.Set(headerHAAdmin, "1")
		req.Header.Set(HeaderCall, s.jwt(method, path, nil, For{User: "ben"}, nil))
		rec := httptest.NewRecorder()
		h.ServeHTTP(rec, req)
		return rec
	}
	// When it calls PUT /v1/ui/config
	rec := call(http.MethodPut, "/v1/ui/config")
	// Then it is 403 naming config.edit: the header is not read
	if rec.Code != http.StatusForbidden || !strings.Contains(rec.Body.String(), "config.edit") {
		t.Fatalf("%d %s", rec.Code, rec.Body)
	}
	// A page call it may make reaches the page as ben's, no admin.
	if rec := call(http.MethodGet, "/v1/ui/memory"); rec.Code != http.StatusOK || rec.Header().Get("X-Seen-User") != "ben" ||
		rec.Header().Get("X-Seen-Admin") != "0" {
		t.Fatalf("%d, user %q admin %q", rec.Code, rec.Header().Get("X-Seen-User"), rec.Header().Get("X-Seen-Admin"))
	}
}

// PM-61 A page call without a signature is refused
func TestPM61_APageCallWithoutASignatureIsRefused(t *testing.T) {
	// Given a service at stage 3
	k, _, _ := pinnedKeeper(t)
	// When a page call comes with the integration's token and the old headers only
	req := httptest.NewRequest(http.MethodGet, "/v1/ui/memory", nil)
	req.Header.Set("Authorization", "Bearer "+integrationToken)
	req.Header.Set(headerHAUser, "anna")
	req.Header.Set(headerHAAdmin, "1")
	rec := httptest.NewRecorder()
	k.Check(http.HandlerFunc(func(http.ResponseWriter, *http.Request) {})).ServeHTTP(rec, req)
	// Then it is 401 "this service expects signed calls"
	if rec.Code != http.StatusUnauthorized || !strings.Contains(rec.Body.String(), errSignedCallsOnly) {
		t.Fatalf("%d %s", rec.Code, rec.Body)
	}
}
