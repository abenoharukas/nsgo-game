package postfx

import (
	"github.com/nsgo-dev/nsgo/core"
	"testing"
)

func TestDistortionSetIsBoundedAndCopiesInput(t *testing.T) {
	d := NewDistortion(2)
	in := []DistortRegion{{Center: core.Point{X: 1}}, {Center: core.Point{X: 2}}, {Center: core.Point{X: 3}}}
	d.Set(in)
	in[0].Center.X = 99
	got := d.Regions()
	if len(got) != 2 || got[0].Center.X != 1 || got[1].Center.X != 2 {
		t.Fatalf("regions=%+v", got)
	}
	got[0].Center.X = 88
	if d.Regions()[0].Center.X != 1 {
		t.Fatal("Regions did not return a copy")
	}
}
