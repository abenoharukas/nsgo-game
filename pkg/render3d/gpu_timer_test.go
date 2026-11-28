package render3d

import "testing"

func TestGPUTimerLedger(t *testing.T) {
	timer := NewGPUTimer()
	timer.Begin("opaque")
	timer.End("opaque")
	if len(timer.Last()) != 1 || timer.Last()[0].Label != "opaque" {
		t.Fatal(timer.Last())
	}
}
