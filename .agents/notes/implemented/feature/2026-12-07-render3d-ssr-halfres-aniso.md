# Agent Note: Half-resolution premultiplied SSR and anisotropic GGX roughness filtering

Status: implemented

## Problem

`render3d.SSRPass` previously marched rays only at full output resolution and sampled a single unblurred texel at each hit point. On high-DPI viewports and wide glossy or wet ground surfaces (such as rain-soaked asphalt or polished stone floors), full-resolution ray marching quadruples depth-texture bandwidth while single-tap sampling produces sharp mirror-like aliasing instead of the vertically elongated glossy lobes of microfacet surfaces.

## Decision

`pkg/render3d/ssr.go` extends `SSRConfig` and `SSRPass` in place without introducing a parallel post-processing pass:

- **`SSRConfig.HalfRes` premultiplied offscreen raymarch and bilinear composite**: when `HalfRes` is true, `SSRPass` allocates a `max(width/2, 1) x max(height/2, 1)` offscreen `gpu.RenderTarget` in `colorFormat` (tracked via `trackedTargets` and resized on `Resize` or lazy `SetConfig` switches). `fs_ssr` outputs premultiplied reflection coverage `vec4(refl * w, w)` (`vec4(0)` on misses or sky pixels), and a lightweight `fs_ssr_comp` fullscreen pass bilinearly samples that target and composites `base.rgb * (1 - w) + premul_refl` into `dstColor`, preventing dark silhouette fringes across reflection boundaries at one quarter of the ray-march pixel count.
- **`SSRConfig.RoughnessBlur` 6-tap anisotropic GGX kernel**: `SSRUniform` adds `params3` (`postSSRUniformSize = 192` B). When `RoughnessBlur > 0`, `sample_ssr_aniso` evaluates a 6-tap kernel stretched 3.5x vertically in screen space (`rx <= 0.014`, `ry <= 0.050`), scaled by hit distance, `RoughnessBlur`, and surface roughness from `normalRoughnessTex.a` (defaulting to `0.18` when normals are reconstructed from depth), rotated slightly per pixel with interleaved gradient noise so combined with `HalfRes` bilinear upsampling it yields smooth glossy reflections in a single pass. Leaving `HalfRes: false` and `RoughnessBlur: 0` preserves the exact single-pass full-resolution path.

## Alternatives considered

- **Adding a separate `WetSSRPass` type beside `SSRPass`**: duplicates `ProjMatrix`/`InvProjMatrix` depth reconstruction, `PostStack3D` ping-pong wiring, and normal-texture fallback management. Extending `SSRConfig` lets any `PostStack3D` caller opt into `HalfRes` and `RoughnessBlur` via `SetSSR`.
- **Storing unpremultiplied `(refl, w)` in the half-resolution target**: hardware bilinear upsampling across a hit/miss boundary blends `refl` with `(0, 0, 0)` from missed neighbors while `w` becomes `0.5`, creating dark halos around every reflected silhouette. Premultiplying `(refl * w, w)` before bilinear filtering interpolates energy and coverage consistently.
- **Separable horizontal/vertical Gaussian blur pass after ray marching**: requires two additional render targets and blurs uniformly across hit-distance discontinuities, whereas an inline 6-tap anisotropic lobe scaled by `hit_t` and surface roughness preserves sharp contact reflections (`hit_t -> 0`) while elongating distant vertical streaks at zero extra passes.

## Verification

`pkg/render3d/grading_ssr_test.go` covers `SSRConfig.Validate` refusal of negative or non-finite `RoughnessBlur`, half-resolution `SSRPass` and `PostStack3D` execution (including odd dimensions and runtime `SetConfig` toggling between full-res and `HalfRes`), `Resize` target recreation, and glossy reflection output with `RoughnessBlur > 0`.

## Consequences

- **Benefits**: cuts primary SSR ray-march fragment count by 4x when `HalfRes` is enabled and produces smooth grazing-angle glossy streaks on rough floors and wet roads without extra blur targets.
- **Costs**: `HalfRes` adds one `width/2 x height/2` intermediate color target (`colorFormat`) and one cheap fullscreen composite pass when enabled (`0` extra memory when `HalfRes` remains false); `postSSRUniformSize` grows from 176 to 192 bytes.
