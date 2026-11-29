package save

import (
	"fmt"
	"testing"
)

func TestDiagnosticError(t *testing.T) {
	if DiagnosticError("slot", nil).Code != "ok" {
		t.Fatal()
	}
	d := DiagnosticError("slot", fmt.Errorf("load slot: %w", ErrFutureVersion))
	if d.Code != "future_version" || d.Recoverable {
		t.Fatal(d)
	}
	d = DiagnosticError("slot", fmt.Errorf("decode: %w", ErrCorrupt))
	if d.Code != "corrupt" || !d.Recoverable {
		t.Fatal(d)
	}
}
