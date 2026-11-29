package input_test

import (
	"github.com/nsgo-dev/game/pkg/input"
	"github.com/nsgo-dev/nsgo/core"
	"testing"
)

func TestGestureTwoFingerPan(t *testing.T) {
	g := input.NewGestureRecognizer(nil)
	g.OnTouch(core.TouchEvent{Phase: core.TouchStart, Touches: []core.Touch{{ID: 1, Position: core.Point{X: 10, Y: 20}, Changed: true}, {ID: 2, Position: core.Point{X: 30, Y: 20}, Changed: true}}})
	g.OnTouch(core.TouchEvent{Phase: core.TouchMove, Touches: []core.Touch{{ID: 1, Position: core.Point{X: 14, Y: 25}, Changed: true}, {ID: 2, Position: core.Point{X: 34, Y: 25}, Changed: true}}})
	got, ok := g.Pan()
	if !ok || got.X != 4 || got.Y != 5 {
		t.Fatalf("Pan = %#v, %v", got, ok)
	}
	g.OnTouch(core.TouchEvent{Phase: core.TouchMove, Touches: []core.Touch{{ID: 1, Position: core.Point{X: 14, Y: 25}}, {ID: 2, Position: core.Point{X: 34, Y: 25}}}})
	if got, ok := g.Pan(); !ok || got != (core.Point{}) {
		t.Fatalf("stationary Pan = %#v, %v", got, ok)
	}
}
