package render3d

import "testing"

func TestGPUTimerLedger(t *testing.T) {
	t := NewGPUTimer()
	t.Begin("opaque")
	t.End("opaque")
	if len(t.Last()) != 1 || t.Last()[0].Label != "opaque" {
		t.Fatal(t.Last())
	}
}
