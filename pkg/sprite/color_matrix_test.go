package sprite_test

import (
	"github.com/nsgo-dev/game/pkg/sprite"
	"math"
	"testing"
)

func TestColorMatrixConstructors(t *testing.T) {
	id := sprite.IdentityColorMatrix()
	r, g, b, a := id.Apply(.2, .3, .4, .5)
	if r != .2 || g != .3 || b != .4 || a != .5 {
		t.Fatal("identity changed color")
	}
	gray := sprite.GrayscaleColorMatrix()
	r, g, b, _ = gray.Apply(1, 0, 0, 1)
	if math.Abs(float64(r-g)) > 1e-6 || math.Abs(float64(g-b)) > 1e-6 {
		t.Fatalf("gray=%v,%v,%v", r, g, b)
	}
	inv := sprite.InvertColorMatrix()
	r, _, _, _ = inv.Apply(.2, 0, 0, 1)
	if math.Abs(float64(r-.8)) > 1e-6 {
		t.Fatalf("invert=%v", r)
	}
}
