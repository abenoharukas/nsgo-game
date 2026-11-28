package sprite

import "math"

// ColorMatrix is a straight-alpha 4x5 RGBA transform. Rows are RGBA outputs
// and the final column is a constant offset in normalized color units.
type ColorMatrix struct{ M [20]float32 }

func IdentityColorMatrix() ColorMatrix {
	var c ColorMatrix
	c.M[0], c.M[6], c.M[12], c.M[18] = 1, 1, 1, 1
	return c
}
func (c ColorMatrix) Apply(r, g, b, a float32) (float32, float32, float32, float32) {
	v := [4]float32{r, g, b, a}
	var o [4]float32
	for row := 0; row < 4; row++ {
		o[row] = c.M[row*5+4]
		for col := 0; col < 4; col++ {
			o[row] += c.M[row*5+col] * v[col]
		}
	}
	return o[0], o[1], o[2], o[3]
}
func SaturationColorMatrix(s float32) ColorMatrix {
	c := IdentityColorMatrix()
	lr, lg, lb := float32(.2126), float32(.7152), float32(.0722)
	c.M = [20]float32{lr + (1-lr)*s, lg * (1 - s), lb * (1 - s), 0, 0, lr * (1 - s), lg + (1-lg)*s, lb * (1 - s), 0, 0, lr * (1 - s), lg * (1 - s), lb + (1-lb)*s, 0, 0, 0, 0, 0, 1, 0}
	return c
}
func HueRotateColorMatrix(rad float32) ColorMatrix {
	c := IdentityColorMatrix()
	co, si := float32(math.Cos(float64(rad))), float32(math.Sin(float64(rad)))
	c.M = [20]float32{.213 + .787*co - .213*si, .715 - .715*co - .715*si, .072 - .072*co + .928*si, 0, 0, .213 - .213*co + .143*si, .715 + .285*co + .140*si, .072 - .072*co - .283*si, 0, 0, .213 - .213*co - .787*si, .715 - .715*co + .715*si, .072 + .928*co + .072*si, 0, 0, 0, 0, 0, 1, 0}
	return c
}
func BrightnessColorMatrix(v float32) ColorMatrix {
	c := IdentityColorMatrix()
	c.M[4], c.M[9], c.M[14] = v, v, v
	return c
}
func ContrastColorMatrix(v float32) ColorMatrix {
	c := IdentityColorMatrix()
	o := float32(.5) * (1 - v)
	c.M[0], c.M[6], c.M[12], c.M[4], c.M[9], c.M[14] = v, v, v, o, o, o
	return c
}
func GrayscaleColorMatrix() ColorMatrix { return SaturationColorMatrix(0) }
func InvertColorMatrix() ColorMatrix {
	c := IdentityColorMatrix()
	c.M[0], c.M[6], c.M[12], c.M[4], c.M[9], c.M[14] = -1, -1, -1, 1, 1, 1
	return c
}
func (a ColorMatrix) Concat(b ColorMatrix) ColorMatrix {
	var o ColorMatrix
	for row := 0; row < 4; row++ {
		for col := 0; col < 4; col++ {
			for k := 0; k < 4; k++ {
				o.M[row*5+col] += a.M[row*5+k] * b.M[k*5+col]
			}
		}
		o.M[row*5+4] = a.M[row*5+4]
		for k := 0; k < 4; k++ {
			o.M[row*5+4] += a.M[row*5+k] * b.M[k*5+4]
		}
	}
	return o
}
