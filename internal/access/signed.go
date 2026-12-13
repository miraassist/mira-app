package access

import (
	"bytes"
	"context"
	"crypto/ed25519"
	"crypto/sha256"
	"encoding/base64"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"strings"
	"sync"
	"time"

	"github.com/miraassist/mira-app/internal/api"
	"github.com/miraassist/mira-app/internal/store"
)

// The signed call (docs/spec/permissions.md, The signed call): the
// integration and a companion send, beside their token, a JWT signed with
// their own Ed25519 key, bound to the one call, naming whom it is for.

// HeaderCall carries the signed call's JWT.
const HeaderCall = api.HeaderCall

// The JWT's type and the bounds of its life (decision 6).
const (
	callType  = "mira-call+jwt"
	callLife  = 60 * time.Second
	callAhead = 30 * time.Second
	// maxSignedBody bounds the body read for its hash: the largest a route
	// takes (POST /v1/evaluate with pictures).
	maxSignedBody = 32 << 20
)

// The keys kept: the integration's, and a companion's by its name.
const (
	keyIntegration     = "access.key.integration"
	keyCompanionPrefix = "access.key.companion:"
	errAnotherKey      = "another key is pinned: pair again"
	errAnotherKeyComp  = "another key is pinned for this companion: pair it again"
	errSignedCallsOnly = "this service expects signed calls"
	errUnknownHAUser   = "the Home Assistant user of this call is not known"
	errBadPublicKey    = "public_key is no Ed25519 key (32 bytes, base64url)"
)

// For is whom a signed call is for: one of its fields is set.
type For struct {
	User        string `json:"user,omitempty"`
	Satellite   string `json:"satellite,omitempty"`
	Device      string `json:"device,omitempty"`
	Automation  bool   `json:"automation,omitempty"`
	Integration bool   `json:"integration,omitempty"`
	Companion   string `json:"companion,omitempty"`
}

type callHeader struct {
	Alg string `json:"alg"`
	Typ string `json:"typ"`
	Kid string `json:"kid"`
	JWK *jwk   `json:"jwk,omitempty"`
}

type jwk struct {
	Kty string `json:"kty"`
	Crv string `json:"crv"`
	X   string `json:"x"`
}

type callClaims struct {
	Iss string `json:"iss"`
	Iat int64  `json:"iat"`
	Exp int64  `json:"exp"`
	Jti string `json:"jti"`
	Htm string `json:"htm"`
	Htu string `json:"htu"`
	Bh  string `json:"bh"`
	For For    `json:"for"`
}

// callError is a refused signed call: its status and what failed, never
// the token or the JWT.
type callError struct {
	status int
	msg    string
}

func (e *callError) Error() string { return e.msg }

func refuse(status int, format string, args ...any) error {
	return &callError{status: status, msg: fmt.Sprintf(format, args...)}
}

// Users says whether a Home Assistant user is an admin (decision 13).
type Users interface {
	// Admin is the user's admin flag; known false for a user Home
	// Assistant does not list, after reading its users again.
	Admin(ctx context.Context, id string) (admin, known bool)
}

// KeyID is a public key's id: the start of its SHA-256, base64url.
func KeyID(pub ed25519.PublicKey) string {
	sum := sha256.Sum256(pub)
	return base64.RawURLEncoding.EncodeToString(sum[:12])
}

// ParsePublicKey reads a public key as the pairing and the JWT's jwk give
// it: 32 bytes, base64url without padding.
func ParsePublicKey(s string) (ed25519.PublicKey, error) {
	raw, err := base64.RawURLEncoding.DecodeString(strings.TrimRight(s, "="))
	if err != nil || len(raw) != ed25519.PublicKeySize {
		return nil, errors.New(errBadPublicKey)
	}
	return ed25519.PublicKey(raw), nil
}

// seenCalls keeps the ids of signed calls until their exp (decision 6);
// in memory: after a restart a JWT seen before it could pass again within
// its 60 s (named in the spec, accepted).
type seenCalls struct {
	mu  sync.Mutex
	ids map[string]time.Time
}

// first reports whether id is new, and keeps it until exp.
func (s *seenCalls) first(id string, exp, now time.Time) bool {
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.ids == nil {
		s.ids = map[string]time.Time{}
	}
	for k, until := range s.ids {
		if now.After(until) {
			delete(s.ids, k)
		}
	}
	if _, ok := s.ids[id]; ok {
		return false
	}
	s.ids[id] = exp
	return true
}

// PinIntegrationKey keeps the integration's public key, at a pairing
// (decision 7): a key given there replaces any before it.
func (k *Keeper) PinIntegrationKey(ctx context.Context, publicKey string) error {
	return PinIntegrationKey(ctx, k.store, publicKey)
}

// PinIntegrationKey keeps the integration's public key in st, for the
// pairing, which runs before the service has its keeper.
func PinIntegrationKey(ctx context.Context, st *store.Store, publicKey string) error {
	pub, err := ParsePublicKey(publicKey)
	if err != nil {
		return err
	}
	return st.SetKV(ctx, keyIntegration, base64.RawURLEncoding.EncodeToString(pub))
}

// UnpinIntegrationKey forgets the integration's key, at an unpairing: the
// next pairing brings one anew.
func UnpinIntegrationKey(ctx context.Context, st *store.Store) error {
	if err := st.DeleteKV(ctx, keyIntegration); err != nil && !errors.Is(err, store.ErrNotFound) {
		return err
	}
	return nil
}

// PinCompanionKey keeps a companion's public key, when its pairing is
// allowed (decision 17); an empty key forgets any before it, and the
// companion pins its key on its first signed call.
func (k *Keeper) PinCompanionKey(ctx context.Context, companion, publicKey string) error {
	if publicKey == "" {
		if err := k.store.DeleteKV(ctx, keyCompanionPrefix+companion); err != nil && !errors.Is(err, store.ErrNotFound) {
			return err
		}
		return nil
	}
	pub, err := ParsePublicKey(publicKey)
	if err != nil {
		return err
	}
	return k.pin(ctx, keyCompanionPrefix+companion, pub)
}

func (k *Keeper) pin(ctx context.Context, key string, pub ed25519.PublicKey) error {
	return k.store.SetKV(ctx, key, base64.RawURLEncoding.EncodeToString(pub))
}

// pinned is the key kept under key; nil for none.
func (k *Keeper) pinned(ctx context.Context, key string) (ed25519.PublicKey, error) {
	v, err := k.store.GetKV(ctx, key)
	switch {
	case errors.Is(err, store.ErrNotFound):
		return nil, nil
	case err != nil:
		return nil, err
	}
	return ParsePublicKey(v)
}

// HasIntegrationKey reports whether the integration's key is pinned.
func (k *Keeper) HasIntegrationKey(ctx context.Context) bool {
	pub, err := k.pinned(ctx, keyIntegration)
	return err == nil && pub != nil
}

// verify checks a signed call against the key kept under key (or pins the
// JWT's own key when none is: trust on first use, decision 7), and answers
// whom it is for. r's body is read for its hash and put back.
func (k *Keeper) verify(r *http.Request, key, anotherKey string) (For, error) {
	ctx := r.Context()
	raw := r.Header.Get(HeaderCall)
	parts := strings.Split(raw, ".")
	if len(parts) != 3 {
		return For{}, refuse(http.StatusUnauthorized, "%s is no JWT (three parts)", HeaderCall)
	}
	var h callHeader
	if err := decodePart(parts[0], &h); err != nil {
		return For{}, refuse(http.StatusUnauthorized, "the JWT's header does not read: %v", err)
	}
	if h.Alg != "EdDSA" || h.Typ != callType {
		return For{}, refuse(http.StatusUnauthorized, "the JWT's alg %q or typ %q is not EdDSA, %s", h.Alg, h.Typ, callType)
	}
	pub, err := k.pinned(ctx, key)
	if err != nil {
		return For{}, refuse(http.StatusInternalServerError, "the pinned key could not be read: %v", err)
	}
	firstUse := pub == nil
	if firstUse {
		if h.JWK == nil || h.JWK.Kty != "OKP" || h.JWK.Crv != "Ed25519" {
			return For{}, refuse(http.StatusUnauthorized, "no key is pinned and the JWT carries none (jwk)")
		}
		if pub, err = ParsePublicKey(h.JWK.X); err != nil {
			return For{}, refuse(http.StatusUnauthorized, "the JWT's jwk: %v", err)
		}
	}
	if h.Kid != KeyID(pub) {
		k.log.Warn("a signed call with another key than the pinned one refused", "key", key, "kid", h.Kid,
			"pinned", KeyID(pub), "method", r.Method, "path", r.URL.Path)
		return For{}, refuse(http.StatusUnauthorized, "%s", anotherKey)
	}
	sig, err := base64.RawURLEncoding.DecodeString(parts[2])
	if err != nil || !ed25519.Verify(pub, []byte(parts[0]+"."+parts[1]), sig) {
		return For{}, refuse(http.StatusUnauthorized, "the JWT's signature does not verify against key %s", h.Kid)
	}
	var c callClaims
	if err := decodePart(parts[1], &c); err != nil {
		return For{}, refuse(http.StatusUnauthorized, "the JWT's claims do not read: %v", err)
	}
	body, err := io.ReadAll(io.LimitReader(r.Body, maxSignedBody+1))
	if err != nil {
		return For{}, refuse(http.StatusBadRequest, "the body could not be read for its hash: %v", err)
	}
	r.Body = io.NopCloser(bytes.NewReader(body))
	sum := sha256.Sum256(body)
	now := k.store.Now()
	iat, exp := time.Unix(c.Iat, 0), time.Unix(c.Exp, 0)
	switch {
	case c.Htm != r.Method || c.Htu != r.URL.Path:
		return For{}, refuse(http.StatusUnauthorized, "the JWT is for %s %s, not this call", c.Htm, c.Htu)
	case c.Bh != base64.RawURLEncoding.EncodeToString(sum[:]):
		return For{}, refuse(http.StatusUnauthorized, "the JWT is for another body")
	case exp.Sub(iat) > callLife || !exp.After(iat):
		return For{}, refuse(http.StatusUnauthorized, "the JWT lives %s, at most %s", exp.Sub(iat), callLife)
	case !now.Before(exp):
		return For{}, refuse(http.StatusUnauthorized, "the JWT has expired (%s)", exp.UTC().Format(time.RFC3339))
	case iat.After(now.Add(callAhead)):
		return For{}, refuse(http.StatusUnauthorized, "the JWT is made %s ahead of this service's clock", iat.Sub(now).Round(time.Second))
	case c.Jti == "" || !k.seen.first(key+" "+c.Jti, exp, now):
		return For{}, refuse(http.StatusUnauthorized, "the JWT was used before")
	}
	if firstUse {
		if err := k.pin(ctx, key, pub); err != nil {
			return For{}, refuse(http.StatusInternalServerError, "the key could not be pinned: %v", err)
		}
		k.log.Info("a key pinned on its first signed call", "key", key, "kid", h.Kid)
	}
	return c.For, nil
}

func decodePart(part string, v any) error {
	raw, err := base64.RawURLEncoding.DecodeString(part)
	if err != nil {
		return err
	}
	return json.Unmarshal(raw, v)
}

// rolesFor are the roles of a signed call of the integration (decisions 8
// to 10).
func (k *Keeper) rolesFor(ctx context.Context, f For) ([]string, error) {
	switch {
	case f.User != "":
		if k.users == nil {
			return nil, refuse(http.StatusForbidden, "%s: Home Assistant's users are not read", errUnknownHAUser)
		}
		admin, known := k.users.Admin(ctx, f.User)
		switch {
		case !known:
			return nil, refuse(http.StatusForbidden, "%s", errUnknownHAUser)
		case admin:
			return []string{RoleAdmin}, nil
		}
		return []string{RoleUser}, nil
	case f.Satellite != "":
		return []string{RoleVoice}, nil
	case f.Automation:
		return []string{RoleAutomation}, nil
	case f.Integration:
		return []string{RoleIntegration}, nil
	}
	return nil, refuse(http.StatusUnauthorized, "the JWT's for names no one")
}

// SetUsers gives the check Home Assistant's users.
func (k *Keeper) SetUsers(u Users) { k.users = u }

func writeCallError(w http.ResponseWriter, err error) {
	var ce *callError
	if errors.As(err, &ce) {
		writeJSON(w, ce.status, map[string]string{"error": ce.msg})
		return
	}
	writeJSON(w, http.StatusUnauthorized, map[string]string{"error": err.Error()})
}

// companionCall checks a companion's signed call against its key (pinned
// at its pairing, or on first use): its for must name it.
func (k *Keeper) companionCall(r *http.Request, companion string) (For, error) {
	if r.Header.Get(HeaderCall) == "" {
		return For{}, refuse(http.StatusUnauthorized, "%s", errSignedCallsOnly)
	}
	f, err := k.verify(r, keyCompanionPrefix+companion, errAnotherKeyComp)
	if err != nil {
		return For{}, err
	}
	if f.Companion != companion {
		return For{}, refuse(http.StatusUnauthorized, "the JWT is for %q, not this companion", f.Companion)
	}
	return f, nil
}
