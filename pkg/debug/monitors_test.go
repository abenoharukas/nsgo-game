package debug

import "testing"

func TestMonitorsHistory(t *testing.T) {
	m := NewMonitors(2)
	v := 0.
	m.Add("game/value", "count", func() float64 { v++; return v })
	m.Sample()
	m.Sample()
	m.Sample()
	s := m.Series()
	if len(s) != 1 || len(s[0].Values) != 2 || s[0].Values[1] != 3 {
		t.Fatal(s)
	}
}
