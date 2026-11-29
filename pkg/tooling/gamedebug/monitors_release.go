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

func NewMonitors(int) *Monitors                      { return &Monitors{} }
func (*Monitors) Add(string, string, func() float64) {}
func (*Monitors) Sample()                            {}
func (*Monitors) Series() []MonitorSeries            { return nil }
func (*Monitors) Reset()                             {}
