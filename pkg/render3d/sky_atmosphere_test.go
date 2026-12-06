package render3d_test

import (
	"testing"

	"github.com/nsgo-dev/game/pkg/render3d"
	"github.com/nsgo-dev/nsgo/gpu"
)

func TestSampleAtmosphereCycle(t *testing.T) {
	day := render3d.SampleAtmosphere(13.5)
	night := render3d.SampleAtmosphere(22.5)
	dusk := render3d.SampleAtmosphere(17.5)

	if day.SunIntensity <= night.SunIntensity {
		t.Fatalf("expected day SunIntensity (%v) > night (%v)", day.SunIntensity, night.SunIntensity)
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
}

func TestAtmosphereAndCSMWGSLCompile(t *testing.T) {
	combined := render3d.CameraWGSL + render3d.LightWGSL +
		render3d.AtmosphereWGSLAt(3, 2) +
		render3d.CSMWGSLAt(3, 4) + `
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
}
