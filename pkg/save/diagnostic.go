package save

import (
	"errors"
	"fmt"
)

// LoadDiagnostic explains a save/load outcome for user-facing template UI.
type LoadDiagnostic struct {
	Slot        string
	Code        string
	Message     string
	Recoverable bool
}

// DiagnosticError converts a save error into a stable diagnostic code.
func DiagnosticError(slot string, err error) LoadDiagnostic {
	d := LoadDiagnostic{Slot: slot, Code: "unknown", Message: fmt.Sprint(err), Recoverable: true}
	if err == nil {
		d.Code = "ok"
		d.Message = "save loaded"
		return d
	}
	if errors.Is(err, ErrFutureVersion) {
		d.Code = "future_version"
		d.Recoverable = false
	}
	if errors.Is(err, ErrCorrupt) {
		d.Code = "corrupt"
	}
	return d
}
