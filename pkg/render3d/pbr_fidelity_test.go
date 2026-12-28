package render3d

import (
	"math"
	"testing"

	"github.com/nsgo-dev/nsgo-game/pkg/math3d"
	"github.com/nsgo-dev/nsgo/gpu"
)

func TestEvaluatePBRMultiScatterAndRetroreflection(t *testing.T) {
	n := math3d.Vec3{X: 0, Y: 1, Z: 0}
	// View from 45 deg in +Z, light from same 45 deg in +Z (headlamp geometry: v == l).
	v := math3d.Vec3{X: 0, Y: 1, Z: 1}.Norm()
	lSame := v
	// Mirror reflection direction (-Z, +Y): standard specular peaks here, retroreflection peaks at lSame!
	lMirror := math3d.Vec3{X: 0, Y: 1, Z: -1}.Norm()

	// 1. Multi-scattering energy compensation increases specular on rough metal.
	roughMetal := PBRMaterial{
		BaseColor: math3d.Vec3{X: 1, Y: 0.85, Z: 0.6},
		Metallic:  1.0,
		Roughness: 0.9,
	}
	single := EvaluatePBR(n, v, lMirror, roughMetal)
	roughMetalMS := roughMetal
	roughMetalMS.EnergyCompensation = true
	multi := EvaluatePBR(n, v, lMirror, roughMetalMS)
	if !(multi.X > single.X && multi.Y > single.Y && multi.Z > single.Z) {
		t.Fatalf("expected multi-scattering (%+v) > single-scattering (%+v) on rough metal", multi, single)
	}

	// 2. Retroreflection: at oblique viewing angle (45 deg), standard smooth metal peaks at lMirror
	// and is weak at lSame (where h = v = 45 deg away from n), whereas retroreflection=1.0 reflects
	// light straight back along v, so lSame peaks strongly!
	smoothMetal := PBRMaterial{
		BaseColor: math3d.Vec3{X: 1, Y: 1, Z: 1},
		Metallic:  1.0,
		Roughness: 0.15,
	}
	stdAtSame := EvaluatePBR(n, v, lSame, smoothMetal)
	stdAtMirror := EvaluatePBR(n, v, lMirror, smoothMetal)
	if !(stdAtMirror.X > stdAtSame.X*10) {
		t.Fatalf("sanity: standard smooth metal should peak at mirror (%v) >> headlamp (%v)", stdAtMirror.X, stdAtSame.X)
	}

	retroMetal := smoothMetal
	retroMetal.Retroreflection = 1.0
	retroAtSame := EvaluatePBR(n, v, lSame, retroMetal)
	retroAtMirror := EvaluatePBR(n, v, lMirror, retroMetal)
	if !(retroAtSame.X > retroAtMirror.X*10) {
		t.Fatalf("retroreflective metal should peak at headlamp l==v (%v) >> mirror (%v)", retroAtSame.X, retroAtMirror.X)
	}
	// At l == v with rView = reflect(-v, n), h_retro = normalize(rView + v) = n, so peak matches standard mirror peak!
	if !(math.Abs(float64(retroAtSame.X-stdAtMirror.X)) <= 1e-4) {
		t.Fatalf("retro peak at l==v (%v) should match standard peak at l==reflect(-v,n) (%v)", retroAtSame.X, stdAtMirror.X)
	}

	// 3. IBL retroreflection: directional environment with red at +Z (behind camera) and blue at -Z (mirror dir).
	// Use a 60 deg angle from +Y so |z| > |y| selects the +/-Z cubemap faces unambiguously.
	vOblique := math3d.Vec3{X: 0, Y: 0.5, Z: 0.8660254}.Norm()
	env := &HDRCubemap{
		Size:  2,
		Faces: makeDirectionalHDRFaces(2, [3]float32{0, 0, 1}, [3]float32{1, 0, 0}), // -Z blue, +Z red
	}
	sh := IrradianceSH{}
	iblStd := EvaluateIBLHDRMultiScatter(sh, env, nil, 1.0, n, vOblique, [3]float32{1, 1, 1}, 1.0, 0.1, 1.0, 0.0)
	iblRetro := EvaluateIBLHDRMultiScatter(sh, env, nil, 1.0, n, vOblique, [3]float32{1, 1, 1}, 1.0, 0.1, 1.0, 1.0)
	if !(iblStd[2] > iblStd[0]*5) {
		t.Fatalf("standard IBL should sample -Z (blue): got %+v", iblStd)
	}
	if !(iblRetro[0] > iblRetro[2]*5) {
		t.Fatalf("retroreflective IBL should sample +Z (red): got %+v", iblRetro)
	}
}

func TestPartAWGSLCompileAndDFGLUTUpload(t *testing.T) {
	sr := gpu.NewSoftwareRenderer(32, 32, gpu.FormatRGBA8Unorm)
	t.Cleanup(sr.Close)
	dev := sr.Device()

	lut, err := GenerateDFGLUT(DFGLUTDesc{Size: 16, Samples: 64, IncludeSheen: true, SheenSamples: 32})
	if err != nil {
		t.Fatalf("GenerateDFGLUT: %v", err)
	}
	gpuLUT, err := UploadDFGLUT(nil, dev, lut)
	if err != nil {
		t.Fatalf("UploadDFGLUT: %v", err)
	}
	t.Cleanup(func() { _ = gpuLUT.Close() })
	if !gpuLUT.Valid() || gpuLUT.Size() != 16 {
		t.Fatalf("gpuLUT invalid or wrong size: valid=%v size=%d", gpuLUT.Valid(), gpuLUT.Size())
	}

	shaderSrc := DFGLUTBindingsWGSLForGroup(0, 0, 1) + "\n" + MultiScatterWGSL + "\n" + SpecularAAWGSL + `
struct VSOut {
	@builtin(position) pos: vec4<f32>,
	@location(0) world_normal: vec3<f32>,
}

@vertex
fn vs_main(@builtin(vertex_index) vid: u32) -> VSOut {
	var out: VSOut;
	var p = vec2<f32>(-1.0, -1.0);
	if (vid == 1u) { p = vec2<f32>(3.0, -1.0); }
	else if (vid == 2u) { p = vec2<f32>(-1.0, 3.0); }
	out.pos = vec4<f32>(p, 0.0, 1.0);
	out.world_normal = vec3<f32>(0.0, 1.0, 0.0);
	return out;
}

@fragment
fn fs_main(in: VSOut) -> @location(0) vec4<f32> {
	let n = normalize(in.world_normal);
	let v = normalize(vec3<f32>(0.0, 0.7, 0.7));
	let l = normalize(vec3<f32>(0.0, 0.8, 0.6));
	let kr = specular_aa_kernel_roughness(n, 0.15, 0.2, vec2<f32>(1.0, 1.0));
	let r = specular_aa_filter_roughness(0.35, kr);
	let dfg = sample_dfg_lut(max(dot(n, v), 1e-4), r);
	let ibl_w = pbr_specular_dfg_multiscatter(vec3<f32>(0.9, 0.7, 0.5), dfg.xy);
	let direct = pbr_brdf_multiscatter(n, v, l, vec3<f32>(0.9, 0.7, 0.5), 1.0, r, 0.5);
	return vec4<f32>(direct + ibl_w * 0.1, 1.0);
}
`
	mod, err := gpu.CompileWGSL(shaderSrc)
	if err != nil {
		t.Fatalf("CompileWGSL failed: %v", err)
	}
	bgl, err := dev.CreateBindGroupLayoutDesc(nil, gpu.BindGroupLayoutDesc{
		Label: "dfg-test-bgl",
		Entries: []gpu.BindGroupLayoutEntry{
			{Binding: 0, Visibility: gpu.StageFragment, Type: gpu.BindingTexture},
			{Binding: 1, Visibility: gpu.StageFragment, Type: gpu.BindingSampler},
		},
	})
	if err != nil {
		t.Fatalf("CreateBindGroupLayoutDesc: %v", err)
	}
	t.Cleanup(func() { _ = bgl.Close() })
	pipe, err := dev.CreatePipeline(nil, gpu.PipelineDesc{
		Label:       "pbr-fidelity-test",
		Vertex:      gpu.ShaderStage{Module: mod, EntryPoint: "vs_main"},
		Fragment:    gpu.ShaderStage{Module: mod, EntryPoint: "fs_main"},
		Layouts:     []*gpu.BindGroupLayout{bgl},
		Primitive:   gpu.PrimitiveState{Topology: gpu.TopologyTriangleList, CullMode: gpu.CullNone},
		Targets:     []gpu.ColorTargetState{{Format: gpu.FormatRGBA8Unorm, WriteMask: gpu.ColorWriteAll}},
		SampleCount: 1,
	})
	if err != nil {
		t.Fatalf("CreatePipeline: %v", err)
	}
	t.Cleanup(func() { _ = pipe.Close() })
}

func makeDirectionalHDRFaces(size int, negZ, posZ [3]float32) [6][][3]float32 {
	var faces [6][][3]float32
	// Face order: 0:+X, 1:-X, 2:+Y, 3:-Y, 4:+Z, 5:-Z.
	for f := 0; f < 6; f++ {
		buf := make([][3]float32, size*size)
		var col [3]float32
		switch f {
		case 4:
			col = posZ
		case 5:
			col = negZ
		}
		for i := 0; i < size*size; i++ {
			buf[i] = col
		}
		faces[f] = buf
	}
	return faces
}
