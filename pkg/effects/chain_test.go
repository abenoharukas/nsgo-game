package effects

import (
	"image"
	"testing"
)

func TestChain(t *testing.T) {
	img := image.NewRGBA(image.Rect(0, 0, 1, 1))
	n := 0
	Chain{Func(func(*image.RGBA) { n++ }), Func(func(*image.RGBA) { n++ })}.Apply(img)
	if n != 2 {
		t.Fatal(n)
	}
}
