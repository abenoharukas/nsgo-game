package render3d_test

import (
	"errors"
	"github.com/nsgo-dev/game/pkg/math3d"
	"github.com/nsgo-dev/game/pkg/render3d"
	"github.com/nsgo-dev/nsgo/core"
	"math"
	"testing"
)

func TestBillboardBatchPacking(t *testing.T) {
	b := render3d.BillboardBatch{Instances: []render3d.BillboardInstance{{Center: math3d.Vec3{X: 1, Y: 2, Z: 3}, Size: math3d.Vec2{X: 2, Y: 1}, UVRect: [4]float32{0, 0, 1, 1}, Color: core.Color(0x112233ff), DepthTest: true}}}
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

func TestBillboardBatchValidateRejectsInvalidPivotAndUV(t *testing.T) {
	cases := []render3d.BillboardInstance{
		{Pivot: math3d.Vec2{X: float32(math.Inf(1))}},
		{UVRect: [4]float32{0.2, 0, 0.1, 1}},
		{UVRect: [4]float32{0, 0, 1.1, 1}},
	}
	for i, instance := range cases {
		if err := (render3d.BillboardBatch{Instances: []render3d.BillboardInstance{instance}}).Validate(); !errors.Is(err, render3d.ErrInvalidBillboard) {
			t.Errorf("case %d error = %v, want ErrInvalidBillboard", i, err)
		}
	}
}
