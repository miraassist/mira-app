// Package access keeps the named access tokens beside the integration's and
// checks every call of the HTTP interface against them
// (docs/spec/access-tokens.md). A partner token's call goes on to the
// handlers with the integration's token, so their own checks stay as they
// are; who called travels in the request's context.
package access

import (
	"context"
	"crypto/rand"
	"crypto/sha256"
	"crypto/subtle"
	"encoding/base64"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"log/slog"
	"net/http"
	"slices"
	"strings"
	"sync"
	"time"

	"github.com/miraassist/mira-app/internal/api"
	"github.com/miraassist/mira-app/internal/store"
)

// HeaderPartnerUser names the partner user; Mira trusts it only from a
// caller with the role partner (docs/spec/access-tokens.md, decision 5;
// docs/spec/permissions.md, decision 16).
const HeaderPartnerUser = "X-Partner-User"

// Headers of Home Assistant's proxy, ignored with a partner token
// (decision 10); the same names as internal/ui's.
const (
	headerHAUser  = "X-Mira-HA-User"
	headerHAAdmin = "X-Mira-HA-Admin"
)

// tokenPrefix marks a named token wherever it turns up (a log, a file)
// (docs/spec/permissions.md, decision 16); the two before it stay
// recognised: a partner's and a companion's of earlier versions.
const (
	tokenPrefix        = "mira_t_"
	oldPartnerPrefix   = "mira_p_"
	oldCompanionPrefix = "mira_c_"
)

// namedPrefix reports whether a bearer looks like a named token.
func namedPrefix(bearer string) bool {
	return strings.HasPrefix(bearer, tokenPrefix) || strings.HasPrefix(bearer, oldPartnerPrefix) ||
		strings.HasPrefix(bearer, oldCompanionPrefix)
}

// prefixLen is how much of a token is kept to recognise it on the page.
const prefixLen = 10

// recordTimeout bounds the write of one partner call.
const recordTimeout = 5 * time.Second

// ErrNameTaken: a token of that name exists.
var ErrNameTaken = store.ErrNameTaken

// ErrNoName: a token needs a name.
var ErrNoName = errors.New("a token needs a name")

// Caller is who made a call: a named token (TokenID set) or the
// integration, with the roles that decide what it may
// (docs/spec/permissions.md). Companion is the companion a token belongs
// to.
type Caller struct {
	TokenID     string
	Name        string
	Roles       []string
	Companion   string
	PartnerUser string
	// For is whom a signed call is for (docs/spec/permissions.md); zero
	// for a call with only a token.
	For For
}

// May reports whether the caller has the right. What is a companion's
// own needs the companion the token belongs to: a companion token whose
// registration is gone may call none of it (docs/spec/permissions.md,
// Named tokens).
func (c Caller) May(right api.Right) bool {
	if c.TokenID != "" && c.Companion == "" && slices.Contains(companionOwn, right) {
		others := slices.DeleteFunc(slices.Clone(c.Roles), func(r string) bool { return r == RoleCompanion })
		return Allows(others, right)
	}
	return Allows(c.Roles, right)
}

// companionOwn are the rights that act for the companion a token belongs to.
var companionOwn = []api.Right{api.CompanionRegister, api.ModelsComplete, api.SkillsReload}

// Has reports whether the caller has the role.
func (c Caller) Has(role string) bool { return slices.Contains(c.Roles, role) }

// Integration is the caller of the integration's token.
func (c Caller) Integration() bool { return c.TokenID == "" && c.Name == RoleIntegration }

type ctxKey struct{}

// CallerFrom is the caller a check put into the context; ok is false for
// none (a call without a known token, or the setup before pairing).
func CallerFrom(ctx context.Context) (Caller, bool) {
	c, ok := ctx.Value(ctxKey{}).(Caller)
	return c, ok
}

// Token is one stored token as the page shows it: its roles, and the
// companion it belongs to (docs/spec/permissions.md, decision 16).
type Token struct {
	ID        string    `json:"id"`
	Name      string    `json:"name"`
	Roles     []string  `json:"roles"`
	Companion string    `json:"companion,omitempty"`
	Prefix    string    `json:"prefix"`
	Created   time.Time `json:"created"`
}

// Keeper holds the tokens in memory, so a call costs no read of the
// database; every change writes the database first, then the memory.
type Keeper struct {
	store       *store.Store
	integration string
	log         *slog.Logger
	// rights finds a call's right by its route; set once by SetRoutes
	// before the service answers.
	rights *RouteRights
	// users are Home Assistant's, for a signed call's user (decision 8).
	users Users
	// seen are the ids of signed calls until their exp.
	seen seenCalls
	// unsigned says once per start that the integration does not sign yet.
	unsigned sync.Once
	// unsignedHealth says once per start that the integration reads the
	// health without signing (docs/spec/permissions.md, decision 22).
	unsignedHealth sync.Once

	mu     sync.RWMutex
	byHash map[string]store.AccessToken
}

// New reads the stored tokens.
func New(ctx context.Context, st *store.Store, integrationToken string, log *slog.Logger) (*Keeper, error) {
	if log == nil {
		log = slog.Default()
	}
	k := &Keeper{store: st, integration: integrationToken, log: log}
	if err := k.load(ctx); err != nil {
		return nil, fmt.Errorf("read the access tokens: %w", err)
	}
	return k, nil
}

func (k *Keeper) load(ctx context.Context) error {
	list, err := k.store.AccessTokens(ctx)
	if err != nil {
		return err
	}
	m := make(map[string]store.AccessToken, len(list))
	for _, t := range list {
		m[t.Hash] = t
		// The odd rows of the migration (docs/spec/permissions.md, Named
		// tokens): said at every start until the owner deletes them.
		switch {
		case len(t.Roles) == 0:
			k.log.Warn("an access token has no role and may call nothing; delete it on Mira's page", "token", t.Name)
		case slices.Contains(t.Roles, RoleCompanion) && t.Companion == "":
			k.log.Warn("a companion token has no registration and may call nothing of a companion's own; delete it on Mira's page",
				"token", t.Name)
		}
	}
	k.mu.Lock()
	k.byHash = m
	k.mu.Unlock()
	return nil
}

// HashOf is what is kept of a token: its SHA-256 (decision 11).
func HashOf(token string) string { return hashOf(token) }

func hashOf(token string) string {
	sum := sha256.Sum256([]byte(token))
	return hex.EncodeToString(sum[:])
}

// SetRoutes gives the check every route's right; the service calls it once,
// before it answers.
func (k *Keeper) SetRoutes(rr *RouteRights) { k.rights = rr }

// ErrRole: a role that does not exist, or none.
var ErrRole = errors.New("a token needs at least one known role")

// Make makes a named token with its roles and answers it once; only its
// hash is kept (docs/spec/permissions.md, decision 16).
func (k *Keeper) Make(ctx context.Context, name string, roles ...string) (string, Token, error) {
	name = strings.TrimSpace(name)
	if name == "" {
		return "", Token{}, ErrNoName
	}
	if len(roles) == 0 {
		return "", Token{}, ErrRole
	}
	for _, r := range roles {
		if !KnownRole(r) {
			return "", Token{}, fmt.Errorf("%w: %q", ErrRole, r)
		}
	}
	token, err := newToken(tokenPrefix)
	if err != nil {
		return "", Token{}, err
	}
	t, err := k.store.AddAccessToken(ctx, name, roles, hashOf(token), token[:prefixLen])
	if err != nil {
		return "", Token{}, err
	}
	k.Remember(t)
	return token, tokenOf(t), nil
}

// NewCompanion makes a companion token for the companion of that name
// (decision 49) without keeping it: the caller keeps it in the same
// transaction as the registration (store.PairCompanion) and then hands it
// to Remember.
func NewCompanion(name string) (token string, row store.AccessToken, err error) {
	token, err = newToken(tokenPrefix)
	if err != nil {
		return "", store.AccessToken{}, err
	}
	return token, store.AccessToken{Name: CompanionTokenName(name), Roles: []string{RoleCompanion}, Hash: hashOf(token),
		Prefix: token[:prefixLen], Companion: name}, nil
}

// CompanionTokenName is the name a companion's token is kept under: no
// name a person types on the page clashes with it.
func CompanionTokenName(companion string) string { return "companion:" + companion }

// Remember adds a token kept in the database to the memory.
func (k *Keeper) Remember(t store.AccessToken) {
	k.mu.Lock()
	k.byHash[t.Hash] = t
	k.mu.Unlock()
}

// Forget takes tokens deleted in the database out of the memory.
func (k *Keeper) Forget(ts ...store.AccessToken) {
	k.mu.Lock()
	for _, t := range ts {
		delete(k.byHash, t.Hash)
	}
	k.mu.Unlock()
}

func newToken(prefix string) (string, error) {
	raw := make([]byte, 32)
	if _, err := rand.Read(raw); err != nil {
		return "", fmt.Errorf("random bytes: %w", err)
	}
	return prefix + base64.RawURLEncoding.EncodeToString(raw), nil
}

// Delete withdraws a token; store.ErrNotFound for an unknown id. A
// companion token goes together with its companion's registration
// (docs/spec/companions.md, decision 56).
func (k *Keeper) Delete(ctx context.Context, id string) (Token, error) {
	t, err := k.store.DeleteAccessToken(ctx, id)
	if err != nil {
		return Token{}, err
	}
	k.Forget(t)
	return tokenOf(t), nil
}

// List is the stored tokens, oldest first.
func (k *Keeper) List(ctx context.Context) ([]Token, error) {
	list, err := k.store.AccessTokens(ctx)
	if err != nil {
		return nil, err
	}
	out := make([]Token, 0, len(list))
	for _, t := range list {
		out = append(out, tokenOf(t))
	}
	return out, nil
}

func tokenOf(t store.AccessToken) Token {
	return Token{ID: t.ID, Name: t.Name, Roles: t.Roles, Companion: t.Companion, Prefix: t.Prefix, Created: t.Created}
}

// named finds the named token a bearer is; ok is false for none.
func (k *Keeper) named(bearer string) (store.AccessToken, bool) {
	if !namedPrefix(bearer) {
		return store.AccessToken{}, false
	}
	k.mu.RLock()
	t, ok := k.byHash[hashOf(bearer)]
	k.mu.RUnlock()
	return t, ok
}

func (k *Keeper) isIntegration(bearer string) bool {
	return k.integration != "" && subtle.ConstantTimeCompare([]byte(bearer), []byte(k.integration)) == 1
}

// refused is a named token's 403: the right its roles do not have, or an
// open route, which is for callers without a token.
func refused(right api.Right, open bool) string {
	if right == "" && !open {
		return "a named token may not call this: no route of the interface"
	}
	if open {
		return "a named token may not call this route: it is for callers without a token"
	}
	return fmt.Sprintf("this token may not %s: none of its roles has the right", right)
}

// Check wraps the HTTP interface: it answers GET /v1/whoami, passes a
// partner token's call on with the integration's token, and keeps it in
// the partner activity.
func (k *Keeper) Check(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		bearer := strings.TrimPrefix(r.Header.Get("Authorization"), "Bearer ")
		t, isNamed := k.named(bearer)
		if !isNamed && namedPrefix(bearer) {
			// A token that was deleted (a companion disconnected): 401, so its
			// holder knows (docs/spec/companions.md, "When something fails").
			writeJSON(w, http.StatusUnauthorized, map[string]string{"error": "this token is no longer valid"})
			return
		}
		if !isNamed {
			// Only a partner token carries a partner user (decision 5).
			r.Header.Del(HeaderPartnerUser)
			if r.Method == http.MethodGet && r.URL.Path == "/v1/whoami" {
				k.whoami(w, k.isIntegration(bearer), Caller{})
				return
			}
			if k.isIntegration(bearer) {
				c, err := k.integrationCaller(r)
				if err != nil {
					writeCallError(w, err)
					return
				}
				if ok, right, _ := k.mayIntegration(c, r); !ok {
					k.log.Warn("a signed call of the integration refused", "for", forText(c.For), "roles",
						strings.Join(c.Roles, ","), "method", r.Method, "path", r.URL.Path, "right", right)
					writeJSON(w, http.StatusForbidden, map[string]string{"error": refused(right, false)})
					return
				}
				if c.For != (For{}) {
					// Stage 3: the page's user comes from the signed call,
					// never from what the client sent (decision 4).
					r.Header.Del(headerHAUser)
					r.Header.Del(headerHAAdmin)
					if c.For.User != "" {
						r.Header.Set(headerHAUser, c.For.User)
						admin := "0"
						if c.Has(RoleAdmin) {
							admin = "1"
						}
						r.Header.Set(headerHAAdmin, admin)
					}
				}
				r = r.WithContext(context.WithValue(r.Context(), ctxKey{}, c))
			}
			next.ServeHTTP(w, r)
			return
		}
		c := Caller{TokenID: t.ID, Name: t.Name, Roles: t.Roles, Companion: t.Companion}
		if c.Has(RolePartner) {
			c.PartnerUser = r.Header.Get(HeaderPartnerUser)
		}
		rec := &statusWriter{ResponseWriter: w, status: http.StatusOK}
		if !unrecorded(r) {
			defer func() { k.record(r, c, rec.status) }()
		}
		if r.Method == http.MethodGet && r.URL.Path == "/v1/whoami" {
			k.whoami(rec, false, c)
			return
		}
		// A companion's calls are signed, at once (decision 17).
		if c.Companion != "" && !(r.Method == http.MethodGet && r.URL.Path == "/v1/whoami") {
			f, err := k.companionCall(r, c.Companion)
			if err != nil {
				k.log.Warn("a companion's call refused", "companion", c.Companion, "method", r.Method, "path", r.URL.Path,
					"error", err)
				writeCallError(rec, err)
				return
			}
			c.For = f
		}
		if ok, right, open := k.may(c, r); !ok {
			k.log.Warn("a named token's call refused", "token", c.Name, "roles", strings.Join(c.Roles, ","),
				"method", r.Method, "path", r.URL.Path, "right", right, "open_route", open)
			writeJSON(rec, http.StatusForbidden, map[string]string{"error": refused(right, open)})
			return
		}
		r = r.Clone(context.WithValue(r.Context(), ctxKey{}, c))
		// Without a Home Assistant user (decision 10).
		r.Header.Del(headerHAUser)
		r.Header.Del(headerHAAdmin)
		if k.integration != "" {
			r.Header.Set("Authorization", "Bearer "+k.integration)
		} else {
			r.Header.Del("Authorization")
		}
		next.ServeHTTP(rec, r)
	})
}

// unrecorded is the call a partner token makes all the time and that only
// reads: the state the Partner service asks at a fixed interval (decision
// 22). It gets no row and no log line.
func unrecorded(r *http.Request) bool {
	return r.Method == http.MethodGet && r.URL.Path == "/v1/status"
}

// may reports whether a named token's call is allowed by its roles; the
// right asked for, and whether the route is open (for callers without a
// token). A path no route serves is refused as well.
func (k *Keeper) may(c Caller, r *http.Request) (ok bool, right api.Right, open bool) {
	if k.rights == nil {
		// No route's right known: nothing is allowed to a named token.
		return false, "", false
	}
	right, open, known := k.rights.Of(r)
	switch {
	case !known:
		// No route of the interface: nothing a named token may reach.
		return false, "", false
	case open:
		return false, "", true
	}
	return c.May(right), right, false
}

// Who is GET /v1/whoami's answer: the calling token's name and roles, and
// kind, its first role (integration for the integration's token), for a
// caller of an earlier version that reads it.
type Who struct {
	Kind  string   `json:"kind"`
	Name  string   `json:"name"`
	Roles []string `json:"roles,omitempty"`
}

func (k *Keeper) whoami(w http.ResponseWriter, integration bool, c Caller) {
	switch {
	case c.TokenID != "":
		kind := ""
		if len(c.Roles) > 0 {
			kind = c.Roles[0]
		}
		writeJSON(w, http.StatusOK, Who{Name: c.Name, Kind: kind, Roles: c.Roles})
	case integration:
		writeJSON(w, http.StatusOK, Who{Name: RoleIntegration, Kind: RoleIntegration, Roles: []string{RoleAdmin}})
	default:
		writeJSON(w, http.StatusUnauthorized, map[string]string{"error": "missing or wrong bearer token"})
	}
}

// record keeps one partner call; a failed write does not stop the call
// (it has run already) and leaves a log line.
func (k *Keeper) record(r *http.Request, c Caller, status int) {
	k.log.Info("partner call", "roles", strings.Join(c.Roles, ","), "token", c.Name, "partner_user", c.PartnerUser, "method", r.Method,
		"path", r.URL.Path, "status", status)
	// real time: a bound of writing the access log; no test waits for it
	ctx, cancel := context.WithTimeout(context.WithoutCancel(r.Context()), recordTimeout)
	defer cancel()
	err := k.store.RecordAccessCall(ctx, store.AccessCall{TokenID: c.TokenID, TokenName: c.Name,
		PartnerUser: c.PartnerUser, Method: r.Method, Path: r.URL.Path, Status: status})
	if err != nil {
		k.log.Warn("could not record a partner call; the call was answered, its record is missing",
			"token", c.Name, "partner_user", c.PartnerUser, "method", r.Method, "path", r.URL.Path, "error", err)
	}
}

// statusWriter remembers the status a handler wrote.
type statusWriter struct {
	http.ResponseWriter
	status int
	wrote  bool
}

func (s *statusWriter) WriteHeader(code int) {
	if !s.wrote {
		s.status, s.wrote = code, true
	}
	s.ResponseWriter.WriteHeader(code)
}

func (s *statusWriter) Write(b []byte) (int, error) {
	s.wrote = true
	return s.ResponseWriter.Write(b)
}

// Flush passes on, for the answers that stream.
func (s *statusWriter) Flush() {
	if f, ok := s.ResponseWriter.(http.Flusher); ok {
		f.Flush()
	}
}

// Unwrap lets http.ResponseController reach the connection.
func (s *statusWriter) Unwrap() http.ResponseWriter { return s.ResponseWriter }

func writeJSON(w http.ResponseWriter, status int, v any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(v)
}

// Activity is a token's calls, newest first, a page of limit from offset.
func (k *Keeper) Activity(ctx context.Context, id string, limit, offset int) ([]store.AccessCall, error) {
	return k.store.AccessCalls(ctx, id, limit, offset)
}

// integrationCaller is the caller of a call with the integration's token:
// with a signed call, the roles of whom it is for; without one, as before
// signed calls, everything (docs/spec/permissions.md, stage 1).
func (k *Keeper) integrationCaller(r *http.Request) (Caller, error) {
	if r.Header.Get(HeaderCall) == "" {
		// Stage 2: once the integration's key is pinned, its token alone is
		// not enough (docs/spec/permissions.md, Backwards compatibility).
		if k.HasIntegrationKey(r.Context()) {
			// The setup of integration 0.51.0 asks the health unsigned
			// right after the pairing pinned its key (decision 22).
			if r.Method == http.MethodGet && r.URL.Path == "/v1/health" {
				k.unsignedHealth.Do(func() {
					k.log.Info("the integration reads the health without signing; only the health is answered so (update the integration)")
				})
				return Caller{Name: RoleIntegration, Roles: []string{RoleIntegration}}, nil
			}
			k.log.Warn("a call with only the integration's token refused: its key is pinned", "method", r.Method,
				"path", r.URL.Path)
			return Caller{}, refuse(http.StatusUnauthorized, "%s", errSignedCallsOnly)
		}
		k.unsigned.Do(func() {
			k.log.Info("the integration does not sign its calls yet; its token counts as an admin's (update the integration)")
		})
		return Caller{Name: RoleIntegration, Roles: []string{RoleAdmin}}, nil
	}
	f, err := k.verify(r, keyIntegration, errAnotherKey)
	if err == nil {
		var roles []string
		if roles, err = k.rolesFor(r.Context(), f); err == nil {
			return Caller{Name: RoleIntegration, Roles: roles, For: f}, nil
		}
	}
	k.log.Warn("a signed call of the integration refused", "method", r.Method, "path", r.URL.Path, "error", err)
	return Caller{}, err
}

// mayIntegration reports whether an integration's call is allowed: an open
// route or a path no route serves is passed on (the mux answers it).
func (k *Keeper) mayIntegration(c Caller, r *http.Request) (ok bool, right api.Right, open bool) {
	if k.rights == nil {
		return true, "", false
	}
	right, open, known := k.rights.Of(r)
	if !known || open {
		return true, right, open
	}
	return c.May(right), right, false
}

// forText is whom a call is for, for a log line.
func forText(f For) string {
	switch {
	case f.User != "":
		return "user " + f.User
	case f.Satellite != "":
		return "satellite " + f.Satellite
	case f.Automation:
		return "automation"
	case f.Integration:
		return "integration"
	case f.Companion != "":
		return "companion " + f.Companion
	}
	return "token only"
}

// WithCaller is ctx with a caller, as the check puts it; for a handler's
// tests.
func WithCaller(ctx context.Context, c Caller) context.Context {
	return context.WithValue(ctx, ctxKey{}, c)
}
