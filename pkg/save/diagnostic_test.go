package save

import "testing"

func TestDiagnosticError(t *testing.T) {
	if DiagnosticError("slot", nil).Code != "ok" {
		t.Fatal()
	}
	d := DiagnosticError("slot", ErrFutureVersion)
	if d.Code != "future_version" || d.Recoverable {
		t.Fatal(d)
	}
}
