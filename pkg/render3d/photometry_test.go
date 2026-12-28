package render3d

import (
	"errors"
	"math"
	"testing"

	"github.com/nsgo-dev/nsgo-game/pkg/math3d"
)

func TestPhysicalCameraExposureFilamentParity(t *testing.T) {
	// Sunny 16: f/16, 1/125 s, ISO 100 -> EV100 = log2(256 * 125) = log2(32000) ≈ 14.965784.
	cam := DefaultPhysicalCameraExposure()
	if err := cam.Validate(); err != nil {
		t.Fatalf("DefaultPhysicalCameraExposure invalid: %v", err)
	}
	ev := cam.EV100()
	wantEV := float32(math.Log2(32000.0))
	if !(math.Abs(float64(ev-wantEV)) <= 1e-5) {
		t.Fatalf("Sunny-16 EV100 = %v, want %v", ev, wantEV)
	}

	// PhotometricExposure(ev) must match PhotometricExposureFromCamera(N, t, S).
	expA := PhotometricExposure(ev)
	expB := cam.Exposure()
	wantExp := float32(1.0 / (1.2 * 32000.0))
	if !(math.Abs(float64(expA-wantExp)) <= 1e-8 && math.Abs(float64(expB-wantExp)) <= 1e-8) {
		t.Fatalf("exposure mismatch: expA=%v expB=%v want=%v", expA, expB, wantExp)
	}

	// Round-trip Luminance <-> EV100 and Illuminance <-> EV100.
	lum := cam.Luminance()
	if !(math.Abs(float64(LuminanceFromEV100(ev)-lum)) <= 1e-3) {
		t.Fatalf("LuminanceFromEV100(%v) = %v, cam.Luminance() = %v", ev, LuminanceFromEV100(ev), lum)
	}
	if !(math.Abs(float64(EV100FromLuminance(lum)-ev)) <= 1e-4) {
		t.Fatalf("EV100FromLuminance(%v) = %v, want %v", lum, EV100FromLuminance(lum), ev)
	}

	illum := cam.Illuminance()
	if !(math.Abs(float64(IlluminanceFromEV100(ev)-illum))/float64(illum) <= 1e-5) {
		t.Fatalf("IlluminanceFromEV100(%v) = %v, cam.Illuminance() = %v", ev, IlluminanceFromEV100(ev), illum)
	}
	if !(math.Abs(float64(EV100FromIlluminance(illum)-ev)) <= 1e-4) {
		t.Fatalf("EV100FromIlluminance(%v) = %v, want %v", illum, EV100FromIlluminance(illum), ev)
	}

	// Physical sanity check: midday sun ~100,000 lux under Sunny-16 camera produces linear luminance ~0.83 on 100% white diffuse (100000 / pi * exp ≈ 0.83).
	sunIrradiance := float32(100000.0)
	whiteDiffuse := sunIrradiance / float32(math.Pi) * cam.Exposure()
	if !(whiteDiffuse >= 0.7 && whiteDiffuse <= 1.0) {
		t.Fatalf("Sunny-16 100k lux white diffuse = %v, expected in [0.7, 1.0]", whiteDiffuse)
	}

	// ToneMapOptions integration.
	tm := DefaultToneMapOptions().WithPhysicalExposure(cam)
	if tm.Exposure != cam.Exposure() {
		t.Fatalf("WithPhysicalExposure set %v, want %v", tm.Exposure, cam.Exposure())
	}

	// Validation errors.
	if err := (PhysicalCameraExposure{Aperture: 0, ShutterSpeed: 0.01, Sensitivity: 100}).Validate(); !errors.Is(err, ErrInvalidPhotometry) {
		t.Fatalf("Aperture=0 err = %v, want ErrInvalidPhotometry", err)
	}
	if err := (PhysicalCameraExposure{Aperture: 4, ShutterSpeed: -1, Sensitivity: 100}).Validate(); !errors.Is(err, ErrInvalidPhotometry) {
		t.Fatalf("ShutterSpeed<0 err = %v, want ErrInvalidPhotometry", err)
	}
	if err := (PhysicalCameraExposure{Aperture: 4, ShutterSpeed: 0.01, Sensitivity: float32(math.NaN())}).Validate(); !errors.Is(err, ErrInvalidPhotometry) {
		t.Fatalf("Sensitivity=NaN err = %v, want ErrInvalidPhotometry", err)
	}
}

func TestPhotometricLightUnitConversions(t *testing.T) {
	// 60W incandescent @ 2.2% efficiency ≈ 901.56 lm.
	lm := LumensFromWatts(60, EfficiencyIncandescent)
	wantLM := float32(60.0 * 0.022 * 683.0)
	if !(math.Abs(float64(lm-wantLM)) <= 1e-3) {
		t.Fatalf("LumensFromWatts = %v, want %v", lm, wantLM)
	}

	// Point light lumens <-> candela round-trip.
	cd := PointLightCandelaFromLumens(800)
	if !(math.Abs(float64(cd-800/(4*math.Pi))) <= 1e-4) {
		t.Fatalf("PointLightCandelaFromLumens(800) = %v", cd)
	}
	if !(math.Abs(float64(PointLightLumensFromCandela(cd)-800)) <= 1e-3) {
		t.Fatalf("PointLightLumensFromCandela round-trip failed")
	}

	// Spot light focused vs unfocused round-trip.
	outer := float32(math.Pi / 4)
	cdFocused := SpotLightCandelaFromLumens(1000, outer, true)
	cdUnfocused := SpotLightCandelaFromLumens(1000, outer, false)
	if !(cdFocused > cdUnfocused) {
		t.Fatalf("focused spot (%v cd) should be brighter on-axis than unfocused (%v cd) for 45 deg cone", cdFocused, cdUnfocused)
	}
	if !(math.Abs(float64(SpotLightLumensFromCandela(cdFocused, outer, true)-1000)) <= 1e-2) {
		t.Fatalf("focused spot round-trip failed")
	}
	if !(math.Abs(float64(SpotLightLumensFromCandela(cdUnfocused, outer, false)-1000)) <= 1e-2) {
		t.Fatalf("unfocused spot round-trip failed")
	}

	// Area light lumens <-> nits round-trip.
	nits := AreaLightLuminanceFromLumens(1000, 2.0)
	if !(math.Abs(float64(nits-1000/(2*math.Pi))) <= 1e-3) {
		t.Fatalf("AreaLightLuminanceFromLumens = %v", nits)
	}
	if !(math.Abs(float64(AreaLightLumensFromLuminance(nits, 2.0)-1000)) <= 1e-2) {
		t.Fatalf("AreaLightLumensFromLuminance round-trip failed")
	}

	// PreExposeLightRig keeps physical 100,000 lux sun well below fp16 max (65504) and does not mutate original.
	rig := LightRig{
		Directional: []DirectionalLight{{
			Direction: math3d.Vec3{X: 0, Y: -1, Z: 0},
			Color:     math3d.Vec3{X: 1, Y: 1, Z: 1},
			Intensity: 100000,
		}},
		Point: []PointLight{{
			Position:  math3d.Vec3{X: 0, Y: 2, Z: 0},
			Color:     math3d.Vec3{X: 1, Y: 1, Z: 1},
			Intensity: PointLightCandelaFromLumens(800),
			Range:     10,
		}},
	}
	cam := DefaultPhysicalCameraExposure()
	pre := PreExposeLightRig(rig, cam.EV100())
	if rig.Directional[0].Intensity != 100000 {
		t.Fatalf("PreExposeLightRig mutated input rig")
	}
	if !(pre.Directional[0].Intensity > 1 && pre.Directional[0].Intensity < 10) {
		t.Fatalf("pre-exposed 100k lux sun intensity = %v, expected ~2.6", pre.Directional[0].Intensity)
	}
}
