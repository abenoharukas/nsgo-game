package scene3d

import (
	"math"
	"testing"
)

func TestFOVYFromFocalLength(t *testing.T) {
	wide := FOVYFromFocalLength(50, 36, 24, 16.0/9, SensorFitAuto)
	portrait := FOVYFromFocalLength(50, 36, 24, 9.0/16, SensorFitAuto)
	if got := wide * 180 / math.Pi; math.Abs(float64(got-22.895)) > 0.01 {
		t.Fatalf("wide fov = %v, want about 22.895 degrees", got)
	}
	if got := portrait * 180 / math.Pi; math.Abs(float64(got-39.598)) > 0.01 {
		t.Fatalf("portrait fov = %v, want about 39.598 degrees", got)
	}
}

func TestFOVYFromFocalLengthFits(t *testing.T) {
	const f, sw, sh, aspect = 35.0, 36.0, 24.0, 2.0
	fovX := 2 * math.Atan(sw/(2*f))
	wantH := 2 * math.Atan(math.Tan(fovX/2)/aspect)
	if got := FOVYFromFocalLength(f, sw, sh, aspect, SensorFitHorizontal); math.Abs(float64(got)-wantH) > 1e-5 {
		t.Fatalf("horizontal fit = %v, want %v", got, wantH)
	}
	wantV := 2 * math.Atan(sh/(2*f))
	if got := FOVYFromFocalLength(f, sw, sh, aspect, SensorFitVertical); math.Abs(float64(got)-wantV) > 1e-5 {
		t.Fatalf("vertical fit = %v, want %v", got, wantV)
	}
	if got := FOVYFromFocalLength(0, sw, sh, aspect, SensorFitAuto); got != 0 {
		t.Fatalf("zero focal length = %v, want 0", got)
	}
}
