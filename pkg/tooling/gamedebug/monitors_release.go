//go:build release

package gamedebug

// MonitorSeries is empty in release builds.
type MonitorSeries struct {
	Name    string
	Unit    string
	Latest  float64
	Samples []float64
}

// Monitors is a zero-cost release stub.
type Monitors struct{}

// NewMonitors returns a no-op monitor registry in release builds.
func NewMonitors(int) *Monitors { return &Monitors{} }

// Add does nothing in release builds.
func (*Monitors) Add(string, string, func() float64) {}

// Sample does nothing in release builds.
func (*Monitors) Sample() {}

// Series returns nil in release builds.
func (*Monitors) Series() []MonitorSeries { return nil }

// Reset does nothing in release builds.
func (*Monitors) Reset() {}
