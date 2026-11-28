package input

import (
	"github.com/nsgo-dev/nsgo/core"
	"testing"
)

func TestPointerSnapshot(t *testing.T) {
	a := &Actions{mousePos: core.Point{X: 10, Y: 20}, hasMousePos: true, MapPoint: func(p core.Point) (core.Point, bool) { return core.Point{X: p.X / 2, Y: p.Y / 2}, true }}
	p, ok := a.Pointer()
	if !ok || p.X != 5 {
		t.Fatal(p, ok)
	}
}
