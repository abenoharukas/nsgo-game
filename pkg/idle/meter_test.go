package idle

import (
	"testing"
	"time"
)

func TestMeterRefillsSpendAndOverCap(t *testing.T) {
	t0 := time.Unix(100, 0)
	m := Meter{Max: 5, Interval: time.Minute, ValueNow: 2, Anchor: t0}
	if got := m.Value(t0.Add(3*time.Minute + 20*time.Second)); got != 5 {
		t.Fatalf("Value = %d, want 5", got)
	}
	if got := m.Add(3, t0.Add(3*time.Minute+20*time.Second)); got != 8 {
		t.Fatalf("Add = %d, want 8", got)
	}
	if got := m.Value(t0.Add(20 * time.Minute)); got != 8 {
		t.Fatalf("over-cap Value = %d, want 8", got)
	}
	if !m.Spend(5, t0.Add(20*time.Minute)) || m.ValueNow != 3 {
		t.Fatalf("Spend left value %d, want 3", m.ValueNow)
	}
	if got := m.Value(t0.Add(21 * time.Minute)); got != 4 {
		t.Fatalf("post-spend refill = %d, want 4", got)
	}
}

func TestMeterClockRewindDoesNotCredit(t *testing.T) {
	t0 := time.Unix(100, 0)
	m := Meter{Max: 5, Interval: time.Minute, ValueNow: 1, Anchor: t0}
	if got := m.Value(t0.Add(-time.Hour)); got != 1 {
		t.Fatalf("rewound Value = %d, want 1", got)
	}
	if got := m.Value(t0.Add(30 * time.Second)); got != 1 {
		t.Fatalf("set-forward Value = %d, want 1", got)
	}
}
