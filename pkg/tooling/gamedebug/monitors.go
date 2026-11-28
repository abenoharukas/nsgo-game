//go:build !release

package gamedebug

import "sync"

// MonitorSeries is the sampled history of one named runtime monitor.
type MonitorSeries struct {
	Name    string
	Unit    string
	Latest  float64
	Samples []float64
}

type monitor struct {
	name, unit string
	sample     func() float64
	values     []float64
	head       int
	count      int
}

// Monitors records named numeric samples for the profiler overlay. Sampling
// reuses its ring buffers and does not allocate after monitors are registered.
type Monitors struct {
	mu      sync.RWMutex
	history int
	items   []monitor
}

// NewMonitors creates a monitor registry retaining history samples per series.
// A non-positive history uses the profiler frame history.
func NewMonitors(history int) *Monitors {
	if history <= 0 {
		history = FrameHistory
	}
	return &Monitors{history: history}
}

// Add registers or replaces a named monitor. Empty names and nil callbacks
// are ignored. Registering an existing name updates its unit and callback
// while preserving its sampled history.
func (m *Monitors) Add(name, unit string, sample func() float64) {
	if m == nil || name == "" || sample == nil {
		return
	}
	m.mu.Lock()
	defer m.mu.Unlock()
	for i := range m.items {
		if m.items[i].name == name {
			m.items[i].unit = unit
			m.items[i].sample = sample
			return
		}
	}
	m.items = append(m.items, monitor{
		name: name, unit: unit, sample: sample,
		values: make([]float64, m.history),
	})
}

// Sample records one value from every registered monitor.
func (m *Monitors) Sample() {
	if m == nil {
		return
	}
	m.mu.Lock()
	defer m.mu.Unlock()
	for i := range m.items {
		item := &m.items[i]
		value := item.sample()
		item.values[item.head] = value
		item.head = (item.head + 1) % len(item.values)
		if item.count < len(item.values) {
			item.count++
		}
	}
}

// Series returns monitor snapshots in registration order. Samples are
// returned chronologically, oldest first.
func (m *Monitors) Series() []MonitorSeries {
	if m == nil {
		return nil
	}
	m.mu.RLock()
	defer m.mu.RUnlock()
	out := make([]MonitorSeries, len(m.items))
	for i, item := range m.items {
		values := make([]float64, item.count)
		start := item.head - item.count
		if start < 0 {
			start += len(item.values)
		}
		for j := range values {
			values[j] = item.values[(start+j)%len(item.values)]
		}
		latest := 0.0
		if item.count > 0 {
			latest = values[len(values)-1]
		}
		out[i] = MonitorSeries{Name: item.name, Unit: item.unit, Latest: latest, Samples: values}
	}
	return out
}

// Reset clears all sampled values while retaining registered monitors.
func (m *Monitors) Reset() {
	if m == nil {
		return
	}
	m.mu.Lock()
	defer m.mu.Unlock()
	for i := range m.items {
		item := &m.items[i]
		clear(item.values)
		item.head = 0
		item.count = 0
	}
}
