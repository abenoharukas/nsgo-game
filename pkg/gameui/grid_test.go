package gameui_test

import (
	"github.com/nsgo-dev/game/pkg/gameui"
	"github.com/nsgo-dev/nsgo/core"
	"testing"
)

func TestGridRectsDeterministic(t *testing.T) {
	r := gameui.GridRects(5, 2, core.Bounds{Size: core.Size{Width: 100, Height: 60}}, 4)
	if len(r) != 5 || r[0].Origin.X != 0 || r[1].Origin.X <= r[0].Origin.X || r[2].Origin.Y <= r[0].Origin.Y {
		t.Fatalf("rects=%v", r)
	}
}
