package render3d

import (
	"errors"
	"image"
	"image/color"
	"math"
	"testing"

	"github.com/nsgo-dev/nsgo-game/pkg/math3d"
)

func TestSpecularAAKernelAndFilter(t *testing.T) {
	opts := DefaultSpecularAAOptions()
	if opts.Variance != DefaultSpecularAAVariance || opts.Threshold != DefaultSpecularAAThreshold {
		t.Fatalf("unexpected defaults: %+v", opts)
	}

	// Flat surface (zero normal derivatives) must leave roughness unchanged.
	kr0 := ComputeKernelRoughness(math3d.Vec3Zero(), math3d.Vec3Zero(), opts)
	if kr0 != 0 {
		t.Fatalf("flat kernelRoughness = %v, want 0", kr0)
	}
	if got := FilterRoughnessSpecularAA(0.25, kr0); got != 0.25 {
		t.Fatalf("FilterRoughnessSpecularAA(0.25, 0) = %v, want 0.25", got)
	}

	// Curved surface raises roughness monotonically and respects Threshold cap.
	du := math3d.Vec3{X: 0.4, Y: 0, Z: 0}
	dv := math3d.Vec3{X: 0, Y: 0.3, Z: 0}
	kr := ComputeKernelRoughness(du, dv, opts)
	wantKR := float32(2.0 * 0.15 * (0.16 + 0.09))
	if !(math.Abs(float64(kr-wantKR)) <= 1e-5) {
		t.Fatalf("kr = %v, want %v", kr, wantKR)
	}
	filtered := FilterRoughnessSpecularAA(0.1, kr)
	if !(filtered > 0.1 && filtered <= 1.0) {
		t.Fatalf("filtered roughness = %v, expected in (0.1, 1.0]", filtered)
	}

	// Huge derivatives must clamp at Threshold.
	huge := math3d.Vec3{X: 100, Y: 100, Z: 100}
	krCap := ComputeKernelRoughness(huge, huge, opts)
	if !(math.Abs(float64(krCap-opts.Threshold)) <= 1e-6) {
		t.Fatalf("capped kr = %v, want %v", krCap, opts.Threshold)
	}

	// Resolution scaling derivativesScale = {2, 2} scales variance by 4x.
	optsScaled := opts
	optsScaled.DerivativesScale = [2]float32{2, 2}
	krScaled := ComputeKernelRoughness(math3d.Vec3{X: 0.1}, math3d.Vec3{}, optsScaled)
	krUnscaled := ComputeKernelRoughness(math3d.Vec3{X: 0.1}, math3d.Vec3{}, opts)
	if !(math.Abs(float64(krScaled-4*krUnscaled)) <= 1e-6) {
		t.Fatalf("scaled kr = %v, want 4x %v", krScaled, krUnscaled)
	}

	// NaN/Inf resilience.
	nan := float32(math.NaN())
	if got := FilterRoughnessSpecularAA(nan, nan); got != 0 {
		t.Fatalf("NaN input gave %v, want 0", got)
	}
}

func TestPrefilterRoughnessMipChain(t *testing.T) {
	if _, err := PrefilterRoughnessMipChain(nil, nil, 0.2, RoughnessPrefilterOptions{}); !errors.Is(err, ErrInvalidSpecularAA) {
		t.Fatalf("nil normalMap err = %v, want ErrInvalidSpecularAA", err)
	}

	// 1. Flat normal map (0, 0, 1) -> (128, 128, 255) should keep roughness near base across all mips.
	flat := image.NewNRGBA(image.Rect(0, 0, 8, 8))
	for y := 0; y < 8; y++ {
		for x := 0; x < 8; x++ {
			flat.SetNRGBA(x, y, color.NRGBA{R: 128, G: 128, B: 255, A: 255})
		}
	}
	flatMips, err := PrefilterRoughnessMipChain(flat, nil, 0.2, RoughnessPrefilterOptions{})
	if err != nil {
		t.Fatalf("flat prefilter failed: %v", err)
	}
	if len(flatMips) != 4 { // 8, 4, 2, 1
		t.Fatalf("len(flatMips) = %d, want 4", len(flatMips))
	}
	mip0Val := flatMips[0].NRGBAAt(0, 0).R
	mip3Val := flatMips[3].NRGBAAt(0, 0).R
	if !(math.Abs(float64(mip3Val)-float64(mip0Val)) <= 3) {
		t.Fatalf("flat normal map roughness drifted too much: mip0=%d mip3=%d", mip0Val, mip3Val)
	}

	// 2. High-frequency bumpy checkerboard normal map (+X/+Z vs -X/+Z) must noticeably increase roughness in lower mips.
	bumpy := image.NewNRGBA(image.Rect(0, 0, 8, 8))
	for y := 0; y < 8; y++ {
		for x := 0; x < 8; x++ {
			if (x+y)%2 == 0 {
				bumpy.SetNRGBA(x, y, color.NRGBA{R: 255, G: 128, B: 180, A: 255})
			} else {
				bumpy.SetNRGBA(x, y, color.NRGBA{R: 0, G: 128, B: 180, A: 255})
			}
		}
	}
	bumpyMips, err := PrefilterRoughnessMipChain(bumpy, nil, 0.2, RoughnessPrefilterOptions{})
	if err != nil {
		t.Fatalf("bumpy prefilter failed: %v", err)
	}
	b0 := bumpyMips[0].NRGBAAt(0, 0).R
	b1 := bumpyMips[1].NRGBAAt(0, 0).R
	if b1 <= b0+20 {
		t.Fatalf("expected bumpy normal mip1 roughness (%d) >> mip0 (%d)", b1, b0)
	}
}
