package sprite

import "testing"

func TestColorMatrix(t *testing.T) {
	m := IdentityColorMatrix()
	r, g, b, a := m.Apply(.2, .3, .4, 1)
	if r != .2 || g != .3 || b != .4 || a != 1 {
		t.Fatal()
	}
	r, _, _, _ = Grayscale().Apply(1, 0, 0, 1)
	if r < .2 || r > .22 {
		t.Fatal(r)
	}
}
