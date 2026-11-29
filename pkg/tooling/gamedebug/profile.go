package gamedebug

import (
	"bytes"
	"io"
	"runtime/pprof"
	"time"
)

// ProfileCPU samples the current process for duration and returns a pprof profile.
func ProfileCPU(duration time.Duration) ([]byte, error) {
	if duration <= 0 {
		duration = time.Second / 10
	}
	var b bytes.Buffer
	if err := pprof.StartCPUProfile(&b); err != nil {
		return nil, err
	}
	time.Sleep(duration)
	pprof.StopCPUProfile()
	return b.Bytes(), nil
}

// ProfileHeap returns the current heap profile in pprof format.
func ProfileHeap() ([]byte, error) {
	var b bytes.Buffer
	if err := WriteHeapProfile(&b); err != nil {
		return nil, err
	}
	return b.Bytes(), nil
}

// StartCPUProfile starts Go CPU sampling into w until StopCPUProfile is called, for a start and stop control in an editor or MCP client. It returns an error while another CPU profile, including one started by ProfileCPU, is running.
func StartCPUProfile(w io.Writer) error { return pprof.StartCPUProfile(w) }

// StopCPUProfile stops the CPU profile started by StartCPUProfile and flushes it to its writer. It does nothing when no profile is running.
func StopCPUProfile() { pprof.StopCPUProfile() }

// WriteHeapProfile writes the current heap profile to w in pprof format.
func WriteHeapProfile(w io.Writer) error { return pprof.Lookup("heap").WriteTo(w, 0) }
