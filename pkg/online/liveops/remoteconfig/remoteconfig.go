// Package remoteconfig evaluates signed-document values with deterministic
// account bucketing. Network fetching and signature transport are left to hosts.
package remoteconfig

import (
	"crypto/ed25519"
	"crypto/sha256"
	"encoding/binary"
	"errors"
	"fmt"
	"math"
	"strings"
)

var ErrInvalidSignature = errors.New("remoteconfig: invalid signature")

type ValueType string

const (
	Bool   ValueType = "bool"
	Int    ValueType = "int"
	Float  ValueType = "float"
	String ValueType = "string"
)

type Value struct {
	Type      ValueType
	Default   any
	Overrides []Override
}
type Override struct {
	Salt    string
	Percent int
	Variant any
}
type Config struct{ Values map[string]Value }

// Sign returns an Ed25519 signature over the exact published document bytes.
func Sign(document []byte, key ed25519.PrivateKey) ([]byte, error) {
	if len(key) != ed25519.PrivateKeySize {
		return nil, errors.New("remoteconfig: invalid signing key")
	}
	return ed25519.Sign(key, document), nil
}

// Verify checks an Ed25519 signature over the exact published document bytes.
func Verify(document, signature []byte, key ed25519.PublicKey) error {
	if len(key) != ed25519.PublicKeySize || len(signature) != ed25519.SignatureSize || !ed25519.Verify(key, document, signature) {
		return ErrInvalidSignature
	}
	return nil
}

type Resolver struct {
	active Config
	staged Config
}

func New(c Config) *Resolver       { return &Resolver{active: c, staged: c} }
func (r *Resolver) Activate()      { r.active = r.staged }
func (r *Resolver) Stage(c Config) { r.staged = c }
func (r *Resolver) GetBool(key, id string) bool {
	v := r.resolve(key, id)
	if x, ok := v.(bool); ok {
		return x
	}
	return false
}
func (r *Resolver) GetInt(key, id string) int64 {
	v := r.resolve(key, id)
	switch x := v.(type) {
	case int64:
		return x
	case int:
		return int64(x)
	}
	return 0
}
func (r *Resolver) GetFloat(key, id string) float64 {
	v := r.resolve(key, id)
	if x, ok := v.(float64); ok {
		return x
	}
	return 0
}
func (r *Resolver) GetString(key, id string) string {
	v := r.resolve(key, id)
	if x, ok := v.(string); ok {
		return x
	}
	return ""
}
func (r *Resolver) resolve(key, id string) any {
	v, ok := r.active.Values[key]
	if !ok {
		return nil
	}
	for _, o := range v.Overrides {
		if o.Percent < 0 || o.Percent > 10000 {
			continue
		}
		if Bucket(o.Salt, id) < o.Percent {
			return o.Variant
		}
	}
	return v.Default
}
func Bucket(salt, id string) int {
	h := sha256.Sum256([]byte(salt + "\x00" + id))
	return int(binary.BigEndian.Uint64(h[:8]) % 10000)
}
func Validate(c Config) error {
	for k, v := range c.Values {
		if strings.TrimSpace(k) == "" || v.Default == nil {
			return errors.New("remoteconfig: key has no default")
		}
		switch v.Type {
		case Bool:
			if _, ok := v.Default.(bool); !ok {
				return fmt.Errorf("remoteconfig: %s default is not bool", k)
			}
		case Int:
			switch x := v.Default.(type) {
			case int, int64:
			case float64:
				if math.Trunc(x) != x {
					return fmt.Errorf("remoteconfig: %s default is not int", k)
				}
			default:
				return fmt.Errorf("remoteconfig: %s default is not int", k)
			}
		case Float:
			switch v.Default.(type) {
			case float32, float64, int, int64:
			default:
				return fmt.Errorf("remoteconfig: %s default is not float", k)
			}
		case String:
			if v.Type == String {
				if _, ok := v.Default.(string); !ok {
					return fmt.Errorf("remoteconfig: %s default is not string", k)
				}
			}
		default:
			return fmt.Errorf("remoteconfig: %s has unknown type %q", k, v.Type)
		}
		for _, o := range v.Overrides {
			if o.Percent < 0 || o.Percent > 10000 {
				return fmt.Errorf("remoteconfig: %s override percent %d", k, o.Percent)
			}
		}
		if err := validateOverride(k, v.Type, v.Overrides); err != nil {
			return err
		}
	}
	return nil
}

func validateOverride(key string, typ ValueType, overrides []Override) error {
	for _, o := range overrides {
		if o.Variant == nil {
			return fmt.Errorf("remoteconfig: %s override has no variant", key)
		}
		switch typ {
		case Bool:
			if _, ok := o.Variant.(bool); !ok {
				return fmt.Errorf("remoteconfig: %s override is not bool", key)
			}
		case String:
			if _, ok := o.Variant.(string); !ok {
				return fmt.Errorf("remoteconfig: %s override is not string", key)
			}
		case Int:
			switch x := o.Variant.(type) {
			case int, int64:
			case float64:
				if math.Trunc(x) != x {
					return fmt.Errorf("remoteconfig: %s override is not int", key)
				}
			default:
				return fmt.Errorf("remoteconfig: %s override is not int", key)
			}
		case Float:
			switch o.Variant.(type) {
			case float32, float64, int, int64:
			default:
				return fmt.Errorf("remoteconfig: %s override is not float", key)
			}
		}
	}
	return nil
}
