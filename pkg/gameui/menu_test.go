package gameui

import (
	"github.com/nsgo-dev/nsgo/core"
	"testing"
)

func TestMenuNavigationAndPlacement(t *testing.T) {
	m := Menu{Items: []MenuItem{{Separator: true}, {ID: "a"}, {ID: "b", Disabled: true}, {ID: "c"}}}
	if m.NextEnabled(-1, 1) != 1 || m.NextEnabled(1, 1) != 3 {
		t.Fatal("navigation")
	}
	safe := core.Bounds{Origin: core.Point{X: 0, Y: 0}, Size: core.Size{Width: 300, Height: 200}}
	p := PlaceMenu(core.Bounds{Origin: core.Point{X: 100, Y: 180}, Size: core.Size{Width: 20, Height: 10}}, safe, 120, 80)
	if p.Bounds.Origin.Y >= 180 {
		t.Fatal("did not flip")
	}
}
