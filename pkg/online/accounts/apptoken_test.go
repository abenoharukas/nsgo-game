package accounts

import "testing"

func TestAppAccountTokenStableUUID(t *testing.T) {
	a := AppAccountToken("0123456789abcdef0123456789abcdef")
	b := AppAccountToken("0123456789abcdef0123456789abcdef")
	if a == "" || a != b || len(a) != 36 || a[14] != '4' || a[19] != '8' {
		t.Fatalf("token=%q", a)
	}
	if AppAccountToken("bad") != "" {
		t.Fatal("invalid id accepted")
	}
}
