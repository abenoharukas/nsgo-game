package sprite

import "math"

// ColorMatrix is a row-major 4x5 straight-alpha color transform.
type ColorMatrix [20]float32

func IdentityColorMatrix() ColorMatrix {
	m := ColorMatrix{}
	m[0], m[6], m[12], m[18] = 1, 1, 1, 1
	return m
}
func (m ColorMatrix) Apply(r, g, b, a float32) (float32, float32, float32, float32) {
	v := [4]float32{r, g, b, a}
	o := [4]float32{}
	for i := 0; i < 4; i++ {
		o[i] = m[i*5+4]
		for j := 0; j < 4; j++ {
			o[i] += m[i*5+j] * v[j]
		}
	}
	return o[0], o[1], o[2], o[3]
}
func Grayscale() ColorMatrix {
	m := ColorMatrix{}
	m[0], m[1], m[2] = .2126, .7152, .0722
	m[5], m[6], m[7] = m[0], m[1], m[2]
	m[10], m[11], m[12] = m[0], m[1], m[2]
	m[18] = 1
	return m
}
func Brightness(v float32) ColorMatrix {
	m := IdentityColorMatrix()
	m[4], m[9], m[14] = v, v, v
	return m
}
func Invert() ColorMatrix {
	m := IdentityColorMatrix()
	m[0], m[6], m[12] = -1, -1, -1
	m[4], m[9], m[14] = 1, 1, 1
	return m
}
func HueRotate(rad float32) ColorMatrix {
	c, s := float32(math.Cos(float64(rad))), float32(math.Sin(float64(rad)))
	return ColorMatrix{.213 + .787*c - .213*s, .715 - .715*c - .715*s, .072 - .072*c + .928*s, 0, 0, .213 - .213*c + .143*s, .715 + .285*c + .140*s, .072 - .072*c - .283*s, 0, 0, .213 - .213*c - .787*s, .715 - .715*c + .715*s, .072 + .928*c + .072*s, 0, 0, 0, 0, 0, 1, 0}
}
