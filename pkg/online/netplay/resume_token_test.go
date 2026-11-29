package netplay

import (
	"encoding/base64"
	"errors"
	"testing"
)

func TestResumeTokenRoundTrip(t *testing.T) {
	r := resumeState{peer: 42}
	for i := range r.secret {
		r.secret[i] = byte(i)
	}
	back, err := decodeResumeToken(encodeResumeToken(r))
	if err != nil || back != r {
		t.Fatalf("back=%+v err=%v", back, err)
	}
}

func TestResumeTokenRefusesMalformedTokens(t *testing.T) {
	good, _ := base64.RawURLEncoding.DecodeString(encodeResumeToken(resumeState{peer: 7}))
	otherVersion := append([]byte(nil), good...)
	otherVersion[0]++
	noPeer := append([]byte(nil), good...)
	clear(noPeer[1:5])
	for name, tok := range map[string]string{
		"empty":         "",
		"not base64url": "!!!",
		"trailing pad":  base64.RawURLEncoding.EncodeToString(good) + "=",
		"truncated":     base64.RawURLEncoding.EncodeToString(good[:len(good)-1]),
		"too long":      base64.RawURLEncoding.EncodeToString(append(good, 0)),
		"other version": base64.RawURLEncoding.EncodeToString(otherVersion),
		"peer zero":     base64.RawURLEncoding.EncodeToString(noPeer),
	} {
		if _, err := decodeResumeToken(tok); !errors.Is(err, ErrInvalidResumeToken) {
			t.Errorf("%s: err = %v, want ErrInvalidResumeToken", name, err)
		}
	}
}
