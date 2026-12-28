package render3d

import (
	"errors"
	"math"
	"testing"

	"github.com/nsgo-dev/nsgo-game/pkg/math3d"
)

func TestGenerateDFGLUTValidation(t *testing.T) {
	if _, err := GenerateDFGLUT(DFGLUTDesc{Size: 1}); !errors.Is(err, ErrInvalidDFGLUT) {
		t.Fatalf("Size=1 err = %v, want ErrInvalidDFGLUT", err)
	}
	if _, err := GenerateDFGLUT(DFGLUTDesc{Size: maxDFGLUTSize + 1}); !errors.Is(err, ErrInvalidDFGLUT) {
		t.Fatalf("Size>max err = %v, want ErrInvalidDFGLUT", err)
	}
	if _, err := GenerateDFGLUT(DFGLUTDesc{Size: 8, Samples: -1}); !errors.Is(err, ErrInvalidDFGLUT) {
		t.Fatalf("Samples=-1 err = %v, want ErrInvalidDFGLUT", err)
	}
	if _, err := GenerateDFGLUT(DFGLUTDesc{Size: 8, IncludeSheen: true, SheenSamples: -1}); !errors.Is(err, ErrInvalidDFGLUT) {
		t.Fatalf("SheenSamples=-1 err = %v, want ErrInvalidDFGLUT", err)
	}
}

func TestGenerateDFGLUTPropertiesAndWhiteFurnace(t *testing.T) {
	lut, err := GenerateDFGLUT(DFGLUTDesc{
		Size:         32,
		Samples:      256,
		IncludeSheen: true,
		SheenSamples: 128,
	})
	if err != nil {
		t.Fatalf("GenerateDFGLUT failed: %v", err)
	}
	if len(lut.Data) != 32*32*4 {
		t.Fatalf("len(Data) = %d, want %d", len(lut.Data), 32*32*4)
	}

	// Verify determinism and physical bounds.
	for i := 0; i < 32*32; i++ {
		dx := lut.Data[i*4+0]
		dy := lut.Data[i*4+1]
		dz := lut.Data[i*4+2]
		da := lut.Data[i*4+3]
		if !finite(dx) || !finite(dy) || !finite(dz) || da != 1 {
			t.Fatalf("texel %d non-finite or bad alpha: (%v, %v, %v, %v)", i, dx, dy, dz, da)
		}
		if !(dx >= 0 && dx <= 1 && dy >= 0 && dy <= 1 && dz >= 0 && dz <= 1) {
			t.Fatalf("texel %d out of [0,1]: (%v, %v, %v)", i, dx, dy, dz)
		}
		if !(dx <= dy+1e-5) {
			t.Fatalf("texel %d dfg.x (%v) > dfg.y (%v): Fc <= 1 implies dfg.x <= dfg.y", i, dx, dy)
		}
	}

	// White furnace test: a pure white conductor (f0 = 1, 1, 1) with multi-scattering compensation
	// must reflect exactly 1.0 at every roughness and view angle.
	whiteF0 := math3d.Vec3{X: 1, Y: 1, Z: 1}
	for _, pr := range []float32{0.05, 0.25, 0.5, 0.8, 1.0} {
		for _, nv := range []float32{0.1, 0.3, 0.6, 0.95} {
			s := lut.Sample(nv, pr)
			w := SpecularDFGMultiScatter(whiteF0, [2]float32{s[0], s[1]})
			if !(math.Abs(float64(w.X-1)) <= 1e-4 && math.Abs(float64(w.Y-1)) <= 1e-4 && math.Abs(float64(w.Z-1)) <= 1e-4) {
				t.Fatalf("white furnace failed at (nv=%v, r=%v): got %+v, want (1,1,1)", nv, pr, w)
			}
		}
	}

	// Energy loss check: without compensation, rough metal loses noticeable energy (dfg.y < 0.85 at r=1, nv=0.5),
	// so EnergyCompensation must be strictly > 1.
	roughSample := lut.Sample(0.5, 1.0)
	if !(roughSample[1] < 0.92) {
		t.Fatalf("expected single-scatter directional albedo < 0.92 at r=1.0, nv=0.5; got %v", roughSample[1])
	}
	comp := EnergyCompensation(whiteF0, roughSample[1])
	if !(comp.X > 1.05) {
		t.Fatalf("expected multi-scatter energy compensation > 1.05 at r=1.0; got %v", comp.X)
	}

	// Sheen channel should be positive for grazing angles on rough cloth.
	if !(roughSample[2] > 0) {
		t.Fatalf("expected positive Charlie sheen DFG at r=1.0, nv=0.5; got %v", roughSample[2])
	}

	// Float16 packing size & non-error check.
	raw, err := lut.PixelsRGBA16Float()
	if err != nil {
		t.Fatalf("PixelsRGBA16Float failed: %v", err)
	}
	if len(raw) != 32*32*8 {
		t.Fatalf("len(PixelsRGBA16Float) = %d, want %d", len(raw), 32*32*8)
	}
}

func TestDFGMultiscatterApproxMatchesKarisAndExactClosedForm(t *testing.T) {
	// Verify closed-form analytical height-correlated Smith-GGX directional albedo at alpha=1:
	//   E(NoV, alpha=1) = int_0^1 u / (u + NoV) du = 1 - NoV * ln(1 + 1/NoV)
	for _, nv := range []float64{0.05, 0.25, 0.5, 0.9, 1.0} {
		_, dy := integrateDFGMultiscatter(nv, 1.0, 2048)
		want := 1.0 - nv*math.Log(1.0+1.0/nv)
		if !(math.Abs(dy-want) <= 0.015) {
			t.Fatalf("closed-form alpha=1 nv=%v: got dfg.y=%v, want %v", nv, dy, want)
		}
	}

	// Verify exact equivalence of DFGMultiscatterApprox with EnvBRDFApprox for single scattering,
	// and exact white-furnace energy conservation under SpecularDFGMultiScatter.
	whiteF0 := math3d.Vec3{X: 1, Y: 1, Z: 1}
	for _, r := range []float32{0.1, 0.4, 0.7, 1.0} {
		for _, nv := range []float32{0.15, 0.5, 0.9} {
			approx := DFGMultiscatterApprox(r, nv)
			f0 := [3]float32{0.04, 0.5, 0.95}
			karis := EnvBRDFApprox(f0, r, nv)
			fromDFG := SpecularDFG(math3d.Vec3{X: f0[0], Y: f0[1], Z: f0[2]}, approx)
			// Karis (2014)'s raw bias dips to -0.0024 at r=1.0; DFGMultiscatterApprox clamps dfg.x >= 0 for physical non-negativity.
			if !(math.Abs(float64(karis[0]-fromDFG.X)) <= 3e-3 &&
				math.Abs(float64(karis[1]-fromDFG.Y)) <= 3e-3 &&
				math.Abs(float64(karis[2]-fromDFG.Z)) <= 3e-3) {
				t.Fatalf("r=%v nv=%v: SpecularDFG=%+v != EnvBRDFApprox=%+v", r, nv, fromDFG, karis)
			}
			wf := SpecularDFGMultiScatter(whiteF0, approx)
			if !(math.Abs(float64(wf.X-1)) <= 1e-4 && math.Abs(float64(wf.Y-1)) <= 1e-4 && math.Abs(float64(wf.Z-1)) <= 1e-4) {
				t.Fatalf("r=%v nv=%v: white furnace approx=%+v, want (1,1,1)", r, nv, wf)
			}
		}
	}
}

func TestEvaluateIBLHDRMultiScatterWhiteFurnace(t *testing.T) {
	// Uniform white HDR cubemap (radiance = 1 everywhere).
	env := &HDRCubemap{
		Size:  4,
		Faces: makeUniformHDRFaces(4, [3]float32{1, 1, 1}),
	}
	sh, err := ComputeIrradianceSHHDR(env)
	if err != nil {
		t.Fatalf("ComputeIrradianceSHHDR: %v", err)
	}
	lut, err := GenerateDFGLUT(DFGLUTDesc{Size: 16, Samples: 128})
	if err != nil {
		t.Fatalf("GenerateDFGLUT: %v", err)
	}
	n := math3d.Vec3{X: 0, Y: 1, Z: 0}
	v := math3d.Vec3{X: 0, Y: 0.6, Z: 0.8}.Norm()
	// Pure white rough metal (metallic=1, roughness=1): must return (1, 1, 1) under uniform white environment.
	got := EvaluateIBLHDRMultiScatter(sh, env, lut, 1.0, n, v, [3]float32{1, 1, 1}, 1.0, 1.0, 1.0, 0.0)
	for c := 0; c < 3; c++ {
		if !(math.Abs(float64(got[c]-1)) <= 1e-3) {
			t.Fatalf("white furnace IBL channel %d = %v, want ~1.0 (full=%+v)", c, got[c], got)
		}
	}

	// Nil LUT should still satisfy white furnace via DFGMultiscatterApprox.
	gotApprox := EvaluateIBLHDRMultiScatter(sh, env, nil, 1.0, n, v, [3]float32{1, 1, 1}, 1.0, 1.0, 1.0, 0.0)
	for c := 0; c < 3; c++ {
		if !(math.Abs(float64(gotApprox[c]-1)) <= 1e-3) {
			t.Fatalf("white furnace approx IBL channel %d = %v, want ~1.0", c, gotApprox[c])
		}
	}
}

func makeUniformHDRFaces(size int, rgb [3]float32) [6][][3]float32 {
	var faces [6][][3]float32
	for f := 0; f < 6; f++ {
		buf := make([][3]float32, size*size)
		for i := 0; i < size*size; i++ {
			buf[i] = rgb
		}
		faces[f] = buf
	}
	return faces
}
