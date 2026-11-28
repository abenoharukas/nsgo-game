package effects

import "image"

// Effect transforms a canvas image in place.
type Effect interface{ Apply(*image.RGBA) }

// Chain applies effects in declaration order to a canvas image.
type Chain []Effect

func (c Chain) Apply(img *image.RGBA) {
	if img == nil {
		return
	}
	for _, e := range c {
		if e != nil {
			e.Apply(img)
		}
	}
}

// Func adapts a function to Effect.
type Func func(*image.RGBA)

func (f Func) Apply(img *image.RGBA) { f(img) }
