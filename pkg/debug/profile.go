package debug

import (
	"io"
	"runtime/pprof"
	"sync"
)

var profileMu sync.Mutex

// StartCPUProfile starts Go CPU sampling and refuses concurrent profiles.
func StartCPUProfile(w io.Writer) error {
	profileMu.Lock()
	defer profileMu.Unlock()
	return pprof.StartCPUProfile(w)
}

// StopCPUProfile stops the active CPU profile.
func StopCPUProfile() { pprof.StopCPUProfile() }

// WriteHeapProfile writes the current heap profile.
func WriteHeapProfile(w io.Writer) error { return pprof.Lookup("heap").WriteTo(w, 0) }
