package render3d

import (
	"math"

	"github.com/nsgo-dev/game/pkg/math3d"
)

// MaxDepthLayer is the maximum magnitude of a per-material coplanar depth layer offset accepted by [Material.Validate], [UnlitMaterial.Validate], and [StaticPaletteSlot.Validate], and clamped by [ClampDepthLayer] and [ApplyDepthLayer].
const MaxDepthLayer float32 = 16

const (
	// defaultDepthLayerTargetNDC is the nominal [0, 1] NDC depth step per unit layer (~67 ULPs in Depth24Plus and Depth32Float).
	defaultDepthLayerTargetNDC float32 = 4.0e-6
	// defaultDepthLayerMinNDC is the minimum [0, 1] NDC depth step per unit layer at extreme distance (~8.4 ULPs in Depth24Plus and Depth32Float) so distant coplanar facades remain separated even after homogeneous clip.z / clip.w division.
	defaultDepthLayerMinNDC float32 = 5.0e-7
	// defaultDepthLayerMaxWorld caps the equivalent world-space depth shift per unit layer (0.01 world units, i.e. 1 cm on meter-scale scenes) so close-up cameras do not pull layered overlays through nearby foreground geometry.
	defaultDepthLayerMaxWorld float32 = 0.01
)

// DepthLayerWGSL declares `apply_depth_layer(clip: vec4<f32>, proj: mat4x4<f32>, layer: f32) -> vec4<f32>`, matching CPU [ApplyDepthLayer] for [0, 1] clip-space projections ([math3d.Perspective], [math3d.PerspectiveOffCenter], and [math3d.Ortho]). Positive layers pull coplanar overlays (decals, road markings, window mullions, architectural cladding) slightly toward the camera in clip.z without altering clip.xy or depending on vertex normal orientation; negative layers push backing surfaces slightly away; layer 0, clip.w <= 0, or a vertex outside [0, clip.w] in depth returns clip unchanged so near- and far-plane clipping are preserved.
const DepthLayerWGSL = `fn apply_depth_layer(clip: vec4<f32>, proj: mat4x4<f32>, layer: f32) -> vec4<f32> {
	if (layer == 0.0 || clip.w <= 0.0 || clip.z < 0.0 || clip.z > clip.w) {
		return clip;
	}
	let clamped = clamp(layer, -16.0, 16.0);
	var dz_dd = abs(proj[2][2]);
	if (abs(proj[2][3]) > 0.5) {
		dz_dd = abs(proj[3][2]) / max(clip.w * clip.w, 1e-6);
	}
	let step = min(4.0e-6, max(0.01 * dz_dd, 5.0e-7));
	var out = clip;
	out.z = clamp(clip.z - clamped * step * clip.w, 0.0, clip.w);
	return out;
}
`

// ClampDepthLayer normalizes non-finite or signed-zero layer values to +0 and clamps finite values into [-MaxDepthLayer, MaxDepthLayer].
func ClampDepthLayer(layer float32) float32 {
	if !finite(layer) || layer == 0 {
		return 0
	}
	if layer < -MaxDepthLayer {
		return -MaxDepthLayer
	}
	if layer > MaxDepthLayer {
		return MaxDepthLayer
	}
	return layer
}

// ApplyDepthLayer applies a screen-invariant [0, 1] clip-space depth bias for layer using the camera's projection matrix proj, matching WGSL `apply_depth_layer` in [DepthLayerWGSL]. Clip X, Y, and W are preserved so screen-space raster positions never shift or crack at corners; layer 0, clip.W <= 0, or a vertex outside the depth range (clip.Z < 0 in front of the near plane or clip.Z > clip.W past the far plane) returns clip unchanged so near- and far-plane clipping behave exactly as for unlayered geometry.
func ApplyDepthLayer(clip math3d.Vec4, proj math3d.Mat4, layer float32) math3d.Vec4 {
	clamped := ClampDepthLayer(layer)
	if clamped == 0 || !finite(clip.W) || clip.W <= 0 || !finite(clip.Z) || clip.Z < 0 || clip.Z > clip.W {
		return clip
	}
	dzDD := float32(math.Abs(float64(proj[10])))
	if float32(math.Abs(float64(proj[11]))) > 0.5 {
		denom := max(clip.W*clip.W, 1e-6)
		dzDD = float32(math.Abs(float64(proj[14]))) / denom
	}
	step := min(defaultDepthLayerTargetNDC, max(defaultDepthLayerMaxWorld*dzDD, defaultDepthLayerMinNDC))
	clip.Z = min(max(clip.Z-clamped*step*clip.W, 0), clip.W)
	return clip
}
