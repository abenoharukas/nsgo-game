package debug

import "sort"

type MonitorSeries struct {
	Name, Unit string
	Values     []float64
}
type monitorDef struct {
	name, unit string
	sample     func() float64
	values     []float64
}
type Monitors struct {
	history int
	defs    map[string]*monitorDef
}

func NewMonitors(history int) *Monitors {
	if history <= 0 {
		history = 120
	}
	return &Monitors{history: history, defs: map[string]*monitorDef{}}
}
func (m *Monitors) Add(name, unit string, sample func() float64) {
	if m == nil || name == "" || sample == nil {
		return
	}
	if _, ok := m.defs[name]; !ok {
		m.defs[name] = &monitorDef{name: name, unit: unit, sample: sample}
	}
}
func (m *Monitors) Sample() {
	if m == nil {
		return
	}
	for _, d := range m.defs {
		d.values = append(d.values, d.sample())
		if len(d.values) > m.history {
			d.values = d.values[len(d.values)-m.history:]
		}
	}
}
func (m *Monitors) Series() []MonitorSeries {
	if m == nil {
		return nil
	}
	names := make([]string, 0, len(m.defs))
	for n := range m.defs {
		names = append(names, n)
	}
	sort.Strings(names)
	out := make([]MonitorSeries, 0, len(names))
	for _, n := range names {
		d := m.defs[n]
		out = append(out, MonitorSeries{Name: d.name, Unit: d.unit, Values: append([]float64(nil), d.values...)})
	}
	return out
}
