package render3d_test

import (
	"math"
	"testing"

	"github.com/nsgo-dev/game/pkg/render3d"
)

func TestBlackbodyColorReferenceValues(t *testing.T) {
	cases := []struct {
		kelvin float32
		want   [3]float32
	}{
		{1000, [3]float32{1, 0.0087141, 0}},
		{1900, [3]float32{1, 0.2325859, 0}},
		{2700, [3]float32{1, 0.4154037, 0.0991593}},
		{4000, [3]float32{1, 0.6536571, 0.3773361}},
		{5600, [3]float32{1, 0.8591678, 0.7782953}},
		{6500, [3]float32{1, 0.9429210, 0.9921675}},
		{10000, [3]float32{0.6093265, 0.6952112, 1}},
		{40000, [3]float32{0.3425458, 0.4803844, 1}},
	}
	for _, tc := range cases {
		got := render3d.BlackbodyColor(tc.kelvin)
		values := [3]float32{got.X, got.Y, got.Z}
		for i := range values {
			if math.Abs(float64(values[i]-tc.want[i])) > 1e-3 {
				t.Errorf("BlackbodyColor(%v)[%d] = %.7f, want %.7f", tc.kelvin, i, values[i], tc.want[i])
			}
		}
	}
}

func TestBlackbodyColorRangeAndOrdering(t *testing.T) {
	for _, k := range []float32{1000, 1900, 2700, 4000, 5600, 6500, 10000, 40000} {
		c := render3d.BlackbodyColor(k)
		if c.X < 0 || c.Y < 0 || c.Z < 0 || math.IsNaN(float64(c.X+c.Y+c.Z)) {
			t.Fatalf("BlackbodyColor(%v) = %+v", k, c)
		}
		m := max3(c.X, c.Y, c.Z)
		if math.Abs(float64(m-1)) > 1e-6 {
			t.Errorf("BlackbodyColor(%v) max = %v, want 1", k, m)
		}
	}
	warm := render3d.BlackbodyColor(2700)
	if !(warm.X > warm.Y && warm.Y > warm.Z) {
		t.Errorf("2700 K = %+v, want R > G > B", warm)
	}
	cool := render3d.BlackbodyColor(10000)
	if !(cool.Z > cool.X && cool.Z > cool.Y) {
		t.Errorf("10000 K = %+v, want B dominant", cool)
	}
	nearWhite := render3d.BlackbodyColor(6500)
	if nearWhite.X < 0.9 || nearWhite.Y < 0.9 || nearWhite.Z < 0.9 {
		t.Errorf("6500 K = %+v, want every channel >= 0.9", nearWhite)
	}
	previousRatio := float32(math.Inf(1))
	for k := float32(1000); k <= 40000; k += 100 {
		c := render3d.BlackbodyColor(k)
		ratio := c.X / max(c.Z, 1e-6)
		if ratio > previousRatio+1e-5 {
			t.Errorf("R/B ratio rises at %v K: %v > %v", k, ratio, previousRatio)
		}
		previousRatio = ratio
	}
	if got, want := render3d.BlackbodyColor(0), render3d.BlackbodyColor(1000); got != want {
		t.Errorf("low clamp = %+v, want %+v", got, want)
	}
	if got, want := render3d.BlackbodyColor(50000), render3d.BlackbodyColor(40000); got != want {
		t.Errorf("high clamp = %+v, want %+v", got, want)
	}
}

func max3(a, b, c float32) float32 {
	if a < b {
		a = b
	}
	if a < c {
		a = c
	}
	return a
}
