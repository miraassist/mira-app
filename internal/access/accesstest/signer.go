// Package accesstest signs calls as the integration and a companion do
// (docs/spec/permissions.md, The signed call), for the tests of handlers
// behind the access check.
package accesstest

import (
	"crypto/ed25519"
	"crypto/rand"
	"crypto/sha256"
	"encoding/base64"
	"encoding/json"
	"fmt"
	"sync/atomic"
	"time"
)

// Signer holds one key.
type Signer struct {
	priv ed25519.PrivateKey
	pub  ed25519.PublicKey
	now  func() time.Time
	n    atomic.Int64
}

// New is a signer with a new key, its JWTs made at now's time.
func New(now func() time.Time) *Signer {
	pub, priv, err := ed25519.GenerateKey(rand.Reader)
	if err != nil {
		panic(err)
	}
	return &Signer{priv: priv, pub: pub, now: now}
}

// PublicKey is the key as the pairing hands it over.
func (s *Signer) PublicKey() string { return base64.RawURLEncoding.EncodeToString(s.pub) }

// KeyID is the key's id as the service computes it.
func (s *Signer) KeyID() string {
	sum := sha256.Sum256(s.pub)
	return base64.RawURLEncoding.EncodeToString(sum[:12])
}

// JWT is the X-Mira-Call of one call, for whom (the JWT's "for").
func (s *Signer) JWT(method, path string, body []byte, whom map[string]any) string {
	sum := sha256.Sum256(body)
	now := s.now()
	h, _ := json.Marshal(map[string]any{"alg": "EdDSA", "typ": "mira-call+jwt", "kid": s.KeyID(),
		"jwk": map[string]string{"kty": "OKP", "crv": "Ed25519", "x": s.PublicKey()}})
	c, _ := json.Marshal(map[string]any{"iss": "test", "iat": now.Unix(), "exp": now.Add(60 * time.Second).Unix(),
		"jti": fmt.Sprintf("j%d-%d", now.UnixNano(), s.n.Add(1)), "htm": method, "htu": path,
		"bh": base64.RawURLEncoding.EncodeToString(sum[:]), "for": whom})
	in := base64.RawURLEncoding.EncodeToString(h) + "." + base64.RawURLEncoding.EncodeToString(c)
	return in + "." + base64.RawURLEncoding.EncodeToString(ed25519.Sign(s.priv, []byte(in)))
}
