# Agent Note: 2D lighting light buffer, layer masks, soft shadows, GPU normal maps, and light2d v2

Status: implemented

## Problem

`pkg/lights2d` previously drew ambient darkness with source-over followed by additive light glows directly on the canvas, which washed out hues instead of multiplying light color against underlying surfaces (for example, a red light over a blue wall turned pink-white instead of dark). Every world layer received the same lighting pass with no way to leave background/emissive layers unlit or isolate layer-specific lights and shadows. `Light` lacked cookie textures, directional lights, subtract/mix blend modes, shadow color, soft penumbra, and per-light height; normal mapping ran exclusively on the CPU per pixel; and the `sceneformat` `light2d` / `occluder2d` components could not express any of these fields.

## Decision

1. **Multiplied offscreen light buffer with `Overlay` fallback (`pkg/lights2d/lights.go`)**:
   - `Scene.Mode` defaults to `Multiply` (zero value). `Scene.Draw` / `Scene.DrawMask` renders an opaque ambient baseline (`ambient.rgb * ambient.a`, alpha `1`) plus all matching lights and directional lights into a `core.OffscreenCanvas` keyed by a stable per-scene/mask ID and a 64-bit content hash as `Version`, then composites the light buffer over lit layers with `core.CompositeMultiply`. Static frames keep an identical `Version` and reuse the platform's cached surface without re-rendering.
   - `Mode: Overlay` keeps the direct-to-canvas path (honoring `LightComposite` / `SetLightComposite` as documented in [lights2d SetLightComposite](2026-11-25-lights2d-set-light-composite.md)) for low-power devices without offscreen buffer overhead. `Scene.BufferScale` optionally downscales the offscreen light buffer (for example `0.5` on mobile).
   - **Exact subtractive blending (`BlendSubtract`)**: Canvas2D/CoreGraphics/Cairo/D2D do not expose a native subtract operator, so `BlendSubtract` computes exact channel-wise `max(0, D - S)` inside the clipped light region using `CompositeDifference(#ffffff)` (invert `1 - D`), `CompositeLighter` (add `S` to `min(1, 1 - D + S)`), and `CompositeDifference(#ffffff)` (invert back to `max(0, D - S)`). `BlendMix` uses `CompositeSourceOver`.
   - **Directional lights, colored shadows, and soft shadows (`pkg/lights2d/visibility.go`, `pkg/lights2d/lights.go`)**:
     - `DirectionalLight{Angle, Color, Energy, MaxDistance}` uses `Disabled bool` (zero value active) so struct literals emit immediately. Parallel shadows extrude occluder segments by `MaxDistance` (or the view diagonal when `<= 0`) and erase shadow quads with `CompositeDestinationOut` on a sub-offscreen mask so overlapping shadows never double-cancel.
     - `ShadowSoftness` samples 7 offset visibility polygons (center + 6 ring points) for point/spot lights and 5 angular directions for directional lights. `ShadowColor` clips to the shadow complement via `ClipEvenOdd` (for point/spot lights) or `CompositeSourceIn` over the union shadow mask (for directional lights).
2. **Per-layer light and shadow masks (`pkg/scene`, `pkg/lights2d`, `pkg/sceneformat`)**:
   - `pkg/scene` stays **Stable** with zero Experimental imports: `scene.Layer` adds `LightMask uint32` (`SetLightMask`, `EffectiveLightMask`, defaulting unset struct literals to `1` just like `Opacity`/`Scale`/`Parallax`), and `scene.Scene.DrawLit(d, drawLight)` draws lit world layers first (isolating distinct non-zero masks via offscreen canvases when multiple masks exist so earlier lit layers are not re-multiplied), then unlit world layers (`EffectiveLightMask() == 0`) and `SpaceScreen` layers after the light pass.
   - `Occluder.LightMask` (0 defaults to `DefaultLightMask = 1`), `Light.ItemMask`/`ShadowMask`, and `DirectionalLight.ItemMask`/`ShadowMask` filter illumination and occlusion by bitwise AND (`0` on `ItemMask`/`ShadowMask` matches all lit items/occluders).
   - `sceneformat` adds optional `LightMask *uint32` to `LayerDoc`, `LayerOverride`, `ObjectDoc`, and `ObjectOverride` (landing in `CurrentVersion = 4` alongside [scene modulate and visibility layers](2026-12-02-scene-modulate-visibility-layers-1368.md)); `BuiltScene.Draw` suppresses `BuiltObject.LightMask == 0` objects during the lit layer pass and draws them together with unlit world layers after the light pass.
3. **GPU Kage normal-map shader with CPU fallback (`pkg/lights2d/normalmap_gpu.go`, `pkg/lights2d/normalmap.go`)**:
   - `NormalMapShader()` lazily compiles a Kage fragment shader (`sync.Once`, zero `init()` binary cost) supporting up to `MaxGPUNormalLights = 32` point/spot lights and `MaxGPUDirectionalLights = 4` directional lights in ~1712 bytes of uniforms (well within GLSL ES 3.0 / Metal / D3D11 / WGSL limits).
   - `NormalSprite.Draw` uploads premultiplied diffuse/normal textures once per `Invalidate()` and shades on the GPU via `Drawing.SetShader`, falling back transparently to the cached CPU `ShadeNormalMap` path when shaders are unavailable (`nsgo_noshader`) or `PreferCPU` is set.
4. **Component schema version 2 (`pkg/sceneformat/lights2d.go`, `tools/gameschema/main.go`)**:
   - `Lights2DComponentVersion` advances from `1` to `2` (related to [editor lights2d preview and handles](2026-11-25-editor-lights2d-preview-and-handles.md)). Both `light2d` and `occluder2d` accept `version: 1` or `2`; `light2d` with `version: 1` strictly refuses v2-only fields (`kind: directional`, `energy`, `maxDistance`, `texture`, `textureScale`, `blend`, `shadowColor`, `shadowSoftness`, `height`, `itemMask`, `shadowMask`) while remaining backward-compatible for all v1 files.
   - `occluder2d` gains `lightMask` (default `1`; `0` casts no shadows), `Dependencies` reports `light2d.texture` as `DependencyImage`, and `tools/gameschema` publishes `Light2DComponent` and `Occluder2DComponent` into `website/public/schemas/scene.v*.json`.

## Alternatives considered

### CPU-rasterized `*image.RGBA` light buffer instead of `core.OffscreenCanvas`

Rasterizing every radial gradient, spotlight wedge, texture cookie, and visibility polygon on the CPU into an `*image.RGBA` would give direct arithmetic subtraction without `CompositeDifference` passes. Rejected because CPU per-pixel rasterization of 32 lights at 640×360 or full Retina resolution does not fit a mobile frame budget and duplicates vector path clipping and image resampling that every NSGo platform's native 2D canvas already accelerates. Using `core.OffscreenCanvas` with content-hash versioning keeps light-buffer rendering on the platform renderer, reuses static buffers across frames, and works identically across macOS, Web, Linux, Windows, and `nsgotest.Render`.

### Requiring a `*core.Scope` parameter on `lights2d.Scene.Draw`

Accepting `*core.Scope` so `Scene` could create a managed `core.OffscreenImage` would tie offscreen buffer release to scope disposal. Rejected because it would break the existing `Scene.Draw(d *core.Drawing, bounds core.Bounds)` signature across callers and `sceneformat.BuiltScene.Draw(d *core.Drawing)`. Using stable per-scene/mask high-bit `OffscreenCanvas` IDs updated in place via content-hashed `Version` preserves the zero-scope API while keeping cache cardinality bounded to O(1) entries per scene.

### Using `CompositeMultiply` with inverted color for `BlendSubtract`

Approximating subtractive light by multiplying the buffer by `(1 - S)` avoids two `CompositeDifference` passes. Rejected because `D * (1 - S)` attenuates proportionally rather than subtracting (`0.5 * (1 - 0.5) = 0.25` instead of `0`), diverging from `EvaluateAt`, GPU normal-map `BlendSubtract`, and Godot's subtractive light semantics. The `Difference(#ffffff) -> Lighter(S) -> Difference(#ffffff)` identity computes exact `max(0, D - S)` across all backends using standard composite ops.

## Consequences

- **Benefits**: Accurate hue-preserving multiplied 2D lighting by default with an explicit `Overlay` fallback; per-layer/object/occluder light & shadow masks with unlit layers drawn after lighting; cookie textures, directional parallel shadows, add/subtract/mix blends, colored & soft shadows; single-pass GPU Kage normal mapping (32 lights + 200 sprites measured at ~1.27 ms/frame in `BenchmarkLights2D32Lights200NormalSprites`) with automatic CPU fallback; backward-compatible `light2d` v2 / `occluder2d` YAML format with published JSON schemas.
- **Costs**: `Scene.Draw` in `Multiply` mode allocates one offscreen light buffer surface per active mask (and per shadowed directional light sample), and soft shadows scale visibility-polygon work by 7× (point/spot) or 5× (directional) when `ShadowSoftness > 0`; callers targeting low-end devices can set `Mode: Overlay`, `BufferScale: 0.5`, or `ShadowSoftness: 0`.
- **Verification**: Covered by `pkg/lights2d/lights2d_v2_test.go` (multiply vs overlay, version caching, masks, cookie textures, directional shadows, add/subtract/mix blends, colored & soft shadows, Kage translation across MSL/HLSL/GLSL/GLES, GPU/CPU normal maps, and 32-light / 200-sprite benchmark), `pkg/lights2d/dungeon_screenshot_test.go` (before/after dungeon screenshots under `docs/screenshots/lights2d-dungeon/`), `pkg/scene/lightmask_test.go`, and `pkg/sceneformat/lights2d_test.go`.
