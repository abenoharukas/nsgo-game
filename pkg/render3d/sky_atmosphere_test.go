package render3d_test

import (
	"math"
	"testing"

	"github.com/nsgo-dev/game/pkg/math3d"
	"github.com/nsgo-dev/game/pkg/render3d"
	"github.com/nsgo-dev/game/pkg/scene3d"
	"github.com/nsgo-dev/nsgo/core"
	"github.com/nsgo-dev/nsgo/gpu"
)

func TestSampleAtmosphereCycle(t *testing.T) {
	day := render3d.SampleAtmosphere(13.5)
	night := render3d.SampleAtmosphere(22.5)
	dusk := render3d.SampleAtmosphere(17.5)

	if day.SunIntensity <= night.SunIntensity {
		t.Fatalf("expected day SunIntensity (%v) > night (%v)", day.SunIntensity, night.SunIntensity)
	}
	if day.NightGlow != 0 {
		t.Fatalf("expected daytime NightGlow == 0, got %v", day.NightGlow)
	}
	if night.NightGlow <= day.NightGlow {
		t.Fatalf("expected night NightGlow (%v) > day (%v)", night.NightGlow, day.NightGlow)
	}
	if dusk.GlowStrength <= night.GlowStrength {
		t.Fatalf("expected dusk GlowStrength (%v) > night (%v)", dusk.GlowStrength, night.GlowStrength)
	}
	if len(render3d.DefaultAtmospherePresets()) != 5 {
		t.Fatalf("expected 5 default presets")
	}

	// Verify 24h wrap-around continuity and normalized SunDir.
	for _, pair := range [][2]float64{{0, 24}, {-1.5, 22.5}, {25.5, 1.5}} {
		a := render3d.SampleAtmosphere(pair[0])
		b := render3d.SampleAtmosphere(pair[1])
		if math.Abs(float64(a.SunIntensity-b.SunIntensity)) > 1e-5 ||
			math.Abs(float64(a.NightGlow-b.NightGlow)) > 1e-5 {
			t.Fatalf("24h wrap mismatch for %.1f vs %.1f: %+v vs %+v", pair[0], pair[1], a, b)
		}
		sunLen := a.SunDir.Len()
		if math.Abs(float64(sunLen-1)) > 1e-4 {
			t.Fatalf("expected unit SunDir at hour %.1f, got len=%v", pair[0], sunLen)
		}
	}

	// Verify EncodeAtmosphereUniform size and nil-dst allocation.
	cam := scene3d.NewPerspectiveCamera(math3d.Vec3{Y: 2, Z: 5}, math3d.DegToRad(50), 16.0/9.0, 0.1, 500)
	cam.LookAt(math3d.Vec3{Y: 2, Z: 0}, math3d.Vec3Up())
	buf := render3d.EncodeAtmosphereUniform(nil, day, *cam, 16.0/9.0, 20, 400, 1.1, true)
	if len(buf) != render3d.AtmosphereUniformSize {
		t.Fatalf("EncodeAtmosphereUniform size = %d, want %d", len(buf), render3d.AtmosphereUniformSize)
	}
}

func TestAtmosphereAndCSMWGSLCompile(t *testing.T) {
	for _, tc := range []struct {
		name      string
		atmoGroup uint32
		atmoBind  uint32
		csmGroup  uint32
		csmBind   uint32
	}{
		{"packed_group3", 3, 2, 3, 4},
		{"separate_group2_3", 2, 0, 3, 0},
	} {
		t.Run(tc.name, func(t *testing.T) {
			combined := render3d.CameraWGSL + render3d.LightWGSL +
				render3d.AtmosphereWGSLAt(tc.atmoGroup, tc.atmoBind) +
				render3d.CSMWGSLAt(tc.csmGroup, tc.csmBind) + `
@vertex
fn vs_main(@builtin(vertex_index) vid: u32) -> @builtin(position) vec4<f32> {
	return vec4<f32>(0.0, 0.0, 0.0, 1.0);
}
@fragment
fn fs_main() -> @location(0) vec4<f32> {
	let n = vec3<f32>(0.0, 1.0, 0.0);
	let v = vec3<f32>(0.0, 0.0, 1.0);
	let vis = sample_csm_shadow(vec3<f32>(0.0, 0.0, 0.0), n);
	let lit = shade_pbr_shadowed(vec3<f32>(0.0, 0.0, 0.0), n, v, vec3<f32>(0.8, 0.8, 0.8), 0.0, 0.5, vis)
		+ eval_hemisphere_ibl(n, v, vec3<f32>(0.8, 0.8, 0.8), 0.0, 0.5);
	let fogged = apply_aerial_fog(lit, 100.0, v);
	return vec4<f32>(aces_tonemap(fogged), 1.0);
}
`
			if _, err := gpu.CompileWGSL(combined); err != nil {
				t.Fatalf("combined Atmosphere+CSM WGSL failed to compile: %v", err)
			}
		})
	}
}

func TestSkyDomeSoftwareRender(t *testing.T) {
	if _, err := render3d.NewSkyDome(nil, nil, render3d.SkyDomeOptions{}); err == nil {
		t.Fatalf("expected error for nil device")
	}

	const w, h = 64, 48
	sr := gpu.NewSoftwareRenderer(w, h, gpu.FormatDepth24Plus)
	defer sr.Close()
	dev := sr.Device()

	sky, err := render3d.NewSkyDome(nil, dev, render3d.SkyDomeOptions{
		ColorFormat: dev.SurfaceFormat(),
		DepthFormat: gpu.FormatDepth24Plus,
	})
	if err != nil {
		t.Fatalf("NewSkyDome: %v", err)
	}
	if !sky.Valid() || sky.Buffer() == nil {
		t.Fatalf("expected valid SkyDome with non-nil uniform buffer")
	}

	// Verify MSAA SampleCount pipeline creation also succeeds.
	msaaSky, err := render3d.NewSkyDome(nil, dev, render3d.SkyDomeOptions{
		Label:       "test.sky.msaa4",
		ColorFormat: gpu.FormatRGBA16Float,
		DepthFormat: gpu.FormatDepth32Float,
		SampleCount: 4,
	})
	if err != nil {
		t.Fatalf("NewSkyDome(SampleCount=4): %v", err)
	}
	if !msaaSky.Valid() {
		t.Fatalf("expected valid MSAA SkyDome")
	}

	cam := scene3d.NewPerspectiveCamera(math3d.Vec3{Y: 2, Z: 5}, math3d.DegToRad(50), float32(w)/float32(h), 0.1, 500)
	cam.LookAt(math3d.Vec3{Y: 6, Z: -10}, math3d.Vec3Up())

	renderAt := func(hour float64) float64 {
		state := render3d.SampleAtmosphere(hour)
		sky.Update(dev, state, *cam, float32(w)/float32(h), 20, 400, float32(state.Exposure), true)
		enc := dev.BeginEncoder()
		pass := enc.BeginRenderPass(gpu.RenderPassDesc{
			ColorAttachments: []gpu.ColorAttachment{{
				LoadOp:     gpu.LoadClear,
				StoreOp:    gpu.StoreStore,
				ClearColor: core.RGB(0x000000),
			}},
			DepthStencil: &gpu.DepthStencilAttachment{
				DepthLoadOp:  gpu.LoadClear,
				DepthStoreOp: gpu.StoreStore,
				ClearDepth:   1.0,
			},
		})
		sky.Draw(pass)
		pass.End()
		dev.Submit(enc.Finish())
		if err := sr.LastError(); err != nil {
			t.Fatalf("software renderer at hour %.1f: %v", hour, err)
		}
		return post3dRegionLumaMean(sr.Image(), 4, 4, w-4, h-4)
	}

	dayLuma := renderAt(13.5)
	nightLuma := renderAt(22.5)
	if dayLuma <= 0.15 {
		t.Fatalf("expected bright daytime sky, got luma %.3f", dayLuma)
	}
	if dayLuma <= nightLuma+0.10 {
		t.Fatalf("expected daytime sky (%.3f) meaningfully brighter than night sky (%.3f)", dayLuma, nightLuma)
	}
}
