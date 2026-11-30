package main

import "testing"

func TestSignInRequestForDoesNotReuseTOTP(t *testing.T) {
	req := signInRequest{Operator: "ada", Password: "password", TOTP: "123456"}
	if got := signInRequestFor(req, 0); got.TOTP != req.TOTP {
		t.Fatalf("first service TOTP = %q, want %q", got.TOTP, req.TOTP)
	}
	if got := signInRequestFor(req, 1); got.TOTP != "" {
		t.Fatalf("second service TOTP = %q, want it cleared", got.TOTP)
	}
	if req.TOTP != "123456" {
		t.Fatalf("request was mutated: TOTP = %q", req.TOTP)
	}
}
