//go:build !release

package gamedebug

import "testing"

func TestMonitorsSampleChronologicalRing(t *testing.T) {
	value := 1.0
	m := NewMonitors(2)
	m.Add("entities", "count", func() float64 { return value })
	m.Sample()
	value = 2
	m.Sample()
	value = 3
	m.Sample()
	series := m.Series()
	if len(series) != 1 || series[0].Name != "entities" || series[0].Unit != "count" {
		t.Fatalf("Series = %+v", series)
	}
	if series[0].Latest != 3 || len(series[0].Samples) != 2 || series[0].Samples[0] != 2 || series[0].Samples[1] != 3 {
		t.Fatalf("samples = %+v, want [2 3] latest 3", series[0])
	}
}

func TestMonitorsReplaceAndReset(t *testing.T) {
	m := NewMonitors(4)
	m.Add("fps", "hz", func() float64 { return 60 })
	m.Add("fps", "frames/s", func() float64 { return 30 })
	m.Sample()
	series := m.Series()
	if len(series) != 1 || series[0].Unit != "frames/s" || series[0].Latest != 30 {
		t.Fatalf("replaced monitor = %+v", series)
	}
	m.Reset()
	if got := m.Series()[0].Samples; len(got) != 0 {
		t.Fatalf("samples after Reset = %v, want empty", got)
	}
}

func TestOverlaySamplesMonitors(t *testing.T) {
	m := NewMonitors(2)
	count := 0.0
	m.Add("game/count", "count", func() float64 { return count })
	o := New(Options{Monitors: m})
	o.RecordFrame(0, 0, 0)
	count = 4
	o.RecordFrame(0, 0, 0)
	if got := m.Series()[0].Latest; got != 4 {
		t.Fatalf("overlay monitor latest = %v, want 4", got)
	}
}
