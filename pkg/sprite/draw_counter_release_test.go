//go:build release

package sprite

import "testing"

func TestDrawCounterIsAZeroCostStubInRelease(t *testing.T) {
	c := &DrawCounter{}
	c.Atlas(4)
	c.Single("mirror")
	c.BreakReason("alphaChange")
	c.Layer()
	if c.AtlasCalls != 0 || c.AtlasSprites != 0 || c.SingleCalls != 0 || c.LayerCalls != 0 || len(c.Reasons) != 0 {
		t.Fatalf("release DrawCounter recorded counts: %+v", c)
	}
	if calls, items, batches := c.Totals(); calls != 0 || items != 0 || batches != 0 {
		t.Fatalf("release Totals() = (%d, %d, %d), want zeroes", calls, items, batches)
	}
	var nilCounter *DrawCounter
	nilCounter.Reset()
	nilCounter.Atlas(1)
	nilCounter.Single("lone")
	nilCounter.BreakReason("tint")
	nilCounter.Layer()
}
