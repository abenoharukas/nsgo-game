package identity

import (
	"context"
	"crypto"
	"crypto/ecdsa"
	"crypto/ed25519"
	"crypto/elliptic"
	"crypto/rsa"
	"crypto/sha256"
	"encoding/base64"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"math/big"
	"net/http"
	"strings"
	"sync"
	"time"
)

// OIDC verifies a signed OpenID Connect ID token. JWKSURL must identify the
// issuer's signing-key set. ClientIDs are accepted audience values. The
// default HTTP client is used when Client is nil.
type OIDC struct {
	Issuer    string
	ClientIDs []string
	JWKSURL   string
	Client    *http.Client
	Now       func() time.Time
	Leeway    time.Duration
	mu        sync.Mutex
	keys      map[string]crypto.PublicKey
	fetchedAt time.Time
}

// Apple returns an OIDC verifier configured for Sign in with Apple.
func Apple(clientIDs ...string) *OIDC {
	return &OIDC{Issuer: "https://appleid.apple.com", JWKSURL: "https://appleid.apple.com/auth/keys", ClientIDs: clientIDs}
}

func (o *OIDC) VerifyIdentity(ctx context.Context, token string) (string, error) {
	h, p, sig, signingInput, err := parseJWT(token)
	if err != nil {
		return "", err
	}
	if h.Alg == "" || h.Alg == "none" {
		return "", ErrInvalidToken
	}
	if err := o.verifySignature(ctx, h, sig, signingInput); err != nil {
		return "", err
	}
	if o.Issuer == "" || p.Issuer != o.Issuer || !contains(o.ClientIDs, p.Audience) {
		return "", ErrInvalidToken
	}
	now := time.Now()
	if o.Now != nil {
		now = o.Now()
	}
	leeway := o.Leeway
	if leeway < 0 {
		leeway = 0
	}
	if p.Subject == "" || p.ExpiresAt == 0 || now.Unix() > p.ExpiresAt+int64(leeway/time.Second) || p.NotBefore > 0 && now.Unix()+int64(leeway/time.Second) < p.NotBefore {
		return "", ErrInvalidToken
	}
	return p.Subject, nil
}

type jwtHeader struct {
	Alg string `json:"alg"`
	Kid string `json:"kid"`
}
type jwtPayload struct {
	Issuer    string `json:"iss"`
	Subject   string `json:"sub"`
	Audience  string `json:"aud"`
	ExpiresAt int64  `json:"exp"`
	NotBefore int64  `json:"nbf"`
}

func parseJWT(token string) (jwtHeader, jwtPayload, []byte, []byte, error) {
	parts := strings.Split(token, ".")
	if len(parts) != 3 {
		return jwtHeader{}, jwtPayload{}, nil, nil, ErrInvalidToken
	}
	decode := func(s string, dst any) error {
		b, err := base64.RawURLEncoding.DecodeString(s)
		if err != nil {
			return err
		}
		return json.Unmarshal(b, dst)
	}
	var h jwtHeader
	var p jwtPayload
	if err := decode(parts[0], &h); err != nil || decode(parts[1], &p) != nil {
		return jwtHeader{}, jwtPayload{}, nil, nil, ErrInvalidToken
	}
	sig, err := base64.RawURLEncoding.DecodeString(parts[2])
	if err != nil {
		return jwtHeader{}, jwtPayload{}, nil, nil, ErrInvalidToken
	}
	return h, p, sig, []byte(parts[0] + "." + parts[1]), nil
}

func (o *OIDC) verifySignature(ctx context.Context, h jwtHeader, sig, input []byte) error {
	key, err := o.key(ctx, h.Kid, false)
	if err != nil {
		return ErrInvalidToken
	}
	hash := sha256.Sum256(input)
	switch h.Alg {
	case "RS256":
		k, ok := key.(*rsa.PublicKey)
		if !ok || rsa.VerifyPKCS1v15(k, crypto.SHA256, hash[:], sig) != nil {
			return ErrInvalidToken
		}
	case "ES256":
		k, ok := key.(*ecdsa.PublicKey)
		if !ok || len(sig) != 64 || !ecdsa.Verify(k, hash[:], new(big.Int).SetBytes(sig[:32]), new(big.Int).SetBytes(sig[32:])) {
			return ErrInvalidToken
		}
	case "EdDSA":
		k, ok := key.(ed25519.PublicKey)
		if !ok || !ed25519.Verify(k, input, sig) {
			return ErrInvalidToken
		}
	default:
		return ErrInvalidToken
	}
	return nil
}

func (o *OIDC) key(ctx context.Context, kid string, force bool) (crypto.PublicKey, error) {
	o.mu.Lock()
	if !force && o.keys != nil {
		if k := o.keys[kid]; k != nil {
			o.mu.Unlock()
			return k, nil
		}
	}
	o.mu.Unlock()
	if err := o.fetch(ctx, true); err != nil {
		return nil, err
	}
	o.mu.Lock()
	defer o.mu.Unlock()
	return o.keys[kid], nil
}

func (o *OIDC) fetch(ctx context.Context, force bool) error {
	if o.JWKSURL == "" {
		return errors.New("identity: no JWKS URL")
	}
	o.mu.Lock()
	if !force && len(o.keys) > 0 && time.Since(o.fetchedAt) < 5*time.Minute {
		o.mu.Unlock()
		return nil
	}
	o.mu.Unlock()
	client := o.Client
	if client == nil {
		client = http.DefaultClient
	}
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, o.JWKSURL, nil)
	if err != nil {
		return err
	}
	resp, err := client.Do(req)
	if err != nil {
		return err
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		return fmt.Errorf("identity: JWKS returned %s", resp.Status)
	}
	data, err := io.ReadAll(io.LimitReader(resp.Body, 1<<20))
	if err != nil {
		return err
	}
	var set struct {
		Keys []json.RawMessage `json:"keys"`
	}
	if json.Unmarshal(data, &set) != nil {
		return errors.New("identity: invalid JWKS")
	}
	keys := map[string]crypto.PublicKey{}
	for _, raw := range set.Keys {
		k, kid, err := parseJWK(raw)
		if err == nil && kid != "" {
			keys[kid] = k
		}
	}
	if len(keys) == 0 {
		return errors.New("identity: empty JWKS")
	}
	o.mu.Lock()
	o.keys, o.fetchedAt = keys, time.Now()
	o.mu.Unlock()
	return nil
}

func parseJWK(raw []byte) (crypto.PublicKey, string, error) {
	var v map[string]string
	if err := json.Unmarshal(raw, &v); err != nil {
		return nil, "", err
	}
	kid, kty := v["kid"], v["kty"]
	dec := func(s string) ([]byte, error) { return base64.RawURLEncoding.DecodeString(s) }
	switch kty {
	case "RSA":
		n, err := dec(v["n"])
		if err != nil {
			return nil, "", err
		}
		eb, err := dec(v["e"])
		if err != nil {
			return nil, "", err
		}
		e := 0
		for _, b := range eb {
			e = e<<8 | int(b)
		}
		return &rsa.PublicKey{N: new(big.Int).SetBytes(n), E: e}, kid, nil
	case "EC":
		if v["crv"] != "P-256" {
			return nil, "", errors.New("identity: unsupported curve")
		}
		x, err := dec(v["x"])
		if err != nil {
			return nil, "", err
		}
		y, err := dec(v["y"])
		if err != nil {
			return nil, "", err
		}
		return &ecdsa.PublicKey{Curve: elliptic.P256(), X: new(big.Int).SetBytes(x), Y: new(big.Int).SetBytes(y)}, kid, nil
	case "OKP":
		if v["crv"] != "Ed25519" {
			return nil, "", errors.New("identity: unsupported key")
		}
		x, err := dec(v["x"])
		if err != nil {
			return nil, "", err
		}
		return ed25519.PublicKey(x), kid, nil
	default:
		return nil, "", errors.New("identity: unsupported key type")
	}
}

func contains(values []string, value string) bool {
	for _, v := range values {
		if v == value {
			return true
		}
	}
	return false
}
