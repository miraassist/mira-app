package usage

import (
	"crypto/ed25519"
	"crypto/rand"
	"crypto/sha256"
	"encoding/base32"
	"encoding/base64"
	"encoding/json"
	"errors"
	"fmt"
	"strings"
	"time"
)

// Signed calls to Mira Cloud (docs/spec/usage-reports.md, decision 22): the
// house's usage key signs every call; the usage id is derived from its public
// key, so Mira Cloud checks that both belong together without keeping a key.

// HeaderUsage carries a call's JWT.
const HeaderUsage = "X-Mira-Usage"

const (
	usageJWTType = "mira-usage+jwt"
	// usageJWTLife: a house's clock may be off a minute or two.
	usageJWTLife = 5 * time.Minute
)

var idEncoding = base32.StdEncoding.WithPadding(base32.NoPadding)

// newKey makes a usage key: its seed, base64url.
func newKey() (string, error) {
	seed := make([]byte, ed25519.SeedSize)
	if _, err := rand.Read(seed); err != nil {
		return "", fmt.Errorf("make a usage key: %w", err)
	}
	return base64.RawURLEncoding.EncodeToString(seed), nil
}

// keyOf reads a seed as newKey made it.
func keyOf(seed string) (ed25519.PrivateKey, error) {
	raw, err := base64.RawURLEncoding.DecodeString(seed)
	if err != nil || len(raw) != ed25519.SeedSize {
		return nil, errors.New("the usage key is no Ed25519 seed (32 bytes, base64url)")
	}
	return ed25519.NewKeyFromSeed(raw), nil
}

// IDOf is the usage id of a public key: the first 16 bytes of its SHA-256,
// base32, lowercase.
func IDOf(pub ed25519.PublicKey) string {
	sum := sha256.Sum256(pub)
	return strings.ToLower(idEncoding.EncodeToString(sum[:16]))
}

// sign is the JWT of one call: for its method, path and body, living
// usageJWTLife from now.
func sign(priv ed25519.PrivateKey, method, path string, body []byte, now time.Time) (string, error) {
	pub := priv.Public().(ed25519.PublicKey)
	x := base64.RawURLEncoding.EncodeToString(pub)
	kid := sha256.Sum256(pub)
	jti := make([]byte, 16)
	if _, err := rand.Read(jti); err != nil {
		return "", fmt.Errorf("make a JWT id: %w", err)
	}
	sum := sha256.Sum256(body)
	h, err := json.Marshal(map[string]any{"alg": "EdDSA", "typ": usageJWTType,
		"kid": base64.RawURLEncoding.EncodeToString(kid[:12]), "jwk": map[string]string{"kty": "OKP", "crv": "Ed25519", "x": x}})
	if err != nil {
		return "", err
	}
	c, err := json.Marshal(map[string]any{"sub": IDOf(pub), "iat": now.Unix(), "exp": now.Add(usageJWTLife).Unix(),
		"jti": base64.RawURLEncoding.EncodeToString(jti), "htm": method, "htu": path,
		"bh": base64.RawURLEncoding.EncodeToString(sum[:])})
	if err != nil {
		return "", err
	}
	in := base64.RawURLEncoding.EncodeToString(h) + "." + base64.RawURLEncoding.EncodeToString(c)
	return in + "." + base64.RawURLEncoding.EncodeToString(ed25519.Sign(priv, []byte(in))), nil
}
