package render3d_test

import (
	"github.com/nsgo-dev/game/pkg/math3d"
	"github.com/nsgo-dev/game/pkg/render3d"
	"github.com/nsgo-dev/nsgo/core"
	"testing"
)

func TestBillboardBatchPacking(t *testing.T) {
	b := render3d.BillboardBatch{Instances: []render3d.BillboardInstance{{Center: math3d.Vec3{1, 2, 3}, Size: math3d.Vec2{2, 1}, UVRect: [4]float32{0, 0, 1, 1}, Color: core.Color(0x112233ff), DepthTest: true}}}
	if err := b.Validate(); err != nil {
		t.Fatal(err)
	}
	x := render3d.AppendBillboardData(nil, b.Instances)
	if len(x) != render3d.BillboardInstanceStride {
		t.Fatal(len(x))
	}
	if x[48] != 0x11 || x[54] != 1 {
		t.Fatal("packed attributes missing")
	}
}
