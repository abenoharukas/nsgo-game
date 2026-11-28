package remoteconfig

import (
	"crypto/ed25519"
	"errors"
	"testing"
)

func TestStableBucketAndActivate(t *testing.T) {
	r := New(Config{Values: map[string]Value{"flag": {Type: Bool, Default: false, Overrides: []Override{{Salt: "s", Percent: 10000, Variant: true}}}}})
	if !r.GetBool("flag", "acct") {
		t.Fatal("override")
	}
	r.Stage(Config{Values: map[string]Value{"flag": {Type: Bool, Default: false}}})
	if !r.GetBool("flag", "acct") {
		t.Fatal("stage leaked")
	}
	r.Activate()
	if r.GetBool("flag", "acct") {
		t.Fatal("activate")
	}
	if Bucket("s", "acct") != Bucket("s", "acct") {
		t.Fatal("unstable bucket")
	}
}

func TestSignatureRefusesAlteredDocument(t *testing.T) {
	seed := make([]byte, ed25519.SeedSize)
	key := ed25519.NewKeyFromSeed(seed)
	doc := []byte(`{"version":1,"flag":true}`)
	sig, err := Sign(doc, key)
	if err != nil || Verify(doc, sig, key.Public().(ed25519.PublicKey)) != nil {
		t.Fatalf("signature setup: %v", err)
	}
	if !errors.Is(Verify([]byte(`{"version":1,"flag":false}`), sig, key.Public().(ed25519.PublicKey)), ErrInvalidSignature) {
		t.Fatal("altered document accepted")
	}
}

func TestValidateRejectsTypeMismatch(t *testing.T) {
	err := Validate(Config{Values: map[string]Value{"flag": {Type: Bool, Default: "true"}}})
	if err == nil {
		t.Fatal("type mismatch accepted")
	}
}
