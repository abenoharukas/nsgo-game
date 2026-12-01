//go:build !release

package sprite

import (
	"testing"

	"github.com/nsgo-dev/nsgo/core"
)

func TestDrawCounterReset(t *testing.T) {
	c := &DrawCounter{}
	c.Single("mirror")
	c.Atlas(3)
	c.Layer()
	c.BreakReason("alphaChange")
	if c.SingleCalls != 1 || c.AtlasCalls != 1 || c.AtlasSprites != 3 || c.LayerCalls != 1 || c.Reasons["mirror"] != 1 || c.Reasons["alphaChange"] != 1 {
		t.Fatalf("%+v", c)
	}
	c.Reset()
	if c.SingleCalls != 0 || c.AtlasCalls != 0 || c.AtlasSprites != 0 || c.LayerCalls != 0 || len(c.Reasons) != 0 {
		t.Fatal("not reset")
	}
}

func TestDrawCounterTotals(t *testing.T) {
	c := &DrawCounter{}
	c.Atlas(4)
	c.Single("lone")
	c.Single("mirror")
	c.Layer()
	if calls, items, batches := c.Totals(); calls != 4 || items != 6 || batches != 2 {
		t.Fatalf("Totals() = (%d, %d, %d), want (4, 6, 2)", calls, items, batches)
	}
	var nilCounter *DrawCounter
	if calls, items, batches := nilCounter.Totals(); calls != 0 || items != 0 || batches != 0 {
		t.Fatalf("nil Totals() = (%d, %d, %d), want zeroes", calls, items, batches)
	}
}

func TestBatchDrawCounterReportsAtlasAndBreakReasons(t *testing.T) {
	plainA := NewSprite(testSheet.Frames["hero"])
	plainB := NewSprite(testSheet.Frames["coin"])
	plainB.X = 20
	counter := &DrawCounter{}
	batch := &Batch{Atlas: testSheet, Stats: counter, Sprites: []*Sprite{&plainA, &plainB}}
	var d core.Drawing
	batch.Draw(&d)
	if counter.AtlasCalls != 1 || counter.AtlasSprites != 2 || counter.SingleCalls != 0 {
		t.Fatalf("plain stats = %+v", counter)
	}

	mirrored := NewSprite(testSheet.Frames["hero"])
	mirrored.FlipX = true
	counter.Reset()
	batch.Sprites = []*Sprite{&mirrored}
	batch.Draw(&d)
	if counter.SingleCalls != 1 || counter.Reasons["mirror"] != 1 {
		t.Fatalf("mirror stats = %+v", counter)
	}
}

func TestBatchDrawCounterReportsAlphaChange(t *testing.T) {
	opaque := NewSprite(testSheet.Frames["hero"])
	faded := NewSprite(testSheet.Frames["coin"])
	faded.X = 20
	faded.Alpha = 0.5
	counter := &DrawCounter{}
	batch := &Batch{Atlas: testSheet, Stats: counter, Sprites: []*Sprite{&opaque, &faded}}
	var d core.Drawing
	batch.Draw(&d)
	if counter.AtlasCalls != 0 || counter.SingleCalls != 2 {
		t.Fatalf("alpha change stats = %+v, want two singles", counter)
	}
	if counter.Reasons["alphaChange"] != 1 || counter.Reasons["lone"] != 2 {
		t.Fatalf("alpha change reasons = %v, want alphaChange 1 and lone 2", counter.Reasons)
	}
}

func TestDrawCounterDoesNotAllocateInSteadyState(t *testing.T) {
	counter := &DrawCounter{}
	countOps := func() {
		counter.Reset()
		counter.Atlas(100)
		counter.Single("mirror")
		counter.BreakReason("alphaChange")
		counter.Layer()
	}
	countOps()
	if allocs := testing.AllocsPerRun(20, countOps); allocs != 0 {
		t.Fatalf("steady-state counting allocated %v times per frame, want 0", allocs)
	}

	plainA := NewSprite(testSheet.Frames["hero"])
	plainB := NewSprite(testSheet.Frames["coin"])
	plainB.X = 20
	batch := &Batch{Atlas: testSheet, Sprites: []*Sprite{&plainA, &plainB}}
	d := core.Drawing{Ops: make([]core.DrawOp, 0, 8)}
	draw := func() {
		d.Ops = d.Ops[:0]
		batch.Draw(&d)
	}
	batch.Stats = nil
	nilAllocs := testing.AllocsPerRun(20, draw)
	batch.Stats = counter
	countedAllocs := testing.AllocsPerRun(20, func() {
		counter.Reset()
		draw()
	})
	if countedAllocs > nilAllocs {
		t.Fatalf("counted draw allocated %v times, uncounted %v; the counter must not add allocations", countedAllocs, nilAllocs)
	}
}
