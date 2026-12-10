# Agent Note: Screen-invariant per-material coplanar depth layering in render3d

Status: implemented

## Problem

Architectural, streetscape, and level models frequently place distinct materials on the exact same geometric plane—such as lane markings over asphalt, or stone cladding and window mullions flush against structural concrete columns. Under standard depth testing (`CompareLess` / `CompareLessEqual`), floating-point rounding across vertex transforms produces severe Z-fighting flicker at both near and far viewing distances.

Displacing vertices along mesh normals in world space breaks when exported box meshes carry inward-wound normals, opens visible cracks at mitered corners, and requires modifying source geometry. Conversely, pipeline-level hardware depth bias (`DepthStencilState`) is fixed per `gpu.Pipeline`, which cannot vary per material inside a merged `StaticMegaBatch` draw call ([2026-12-07-render3d-static-mega-batch](2026-12-07-render3d-static-mega-batch.md)) without splitting pipelines and breaking batching, unlike standalone alpha-blended decal passes ([2026-11-24-scene3d-forward-decals](2026-11-24-scene3d-forward-decals.md)).

## Decision

`pkg/render3d` provides per-material screen-invariant `[0, 1]` clip-space depth layering across built-in material pipelines and `StaticMaterialPalette`:

- **Projection-aware clip-Z bias (`pkg/render3d/depth_layer.go`)**: `ApplyDepthLayer(clip, proj, layer)` and `DepthLayerWGSL` (`apply_depth_layer(clip, proj, layer)`) clamp `layer` into `[-MaxDepthLayer, MaxDepthLayer]` (`[-16, 16]`; `0` and `clip.w <= 0` return `clip` bit-identically). The per-layer `[0, 1]` NDC step derives `|dz_ndc / dd|` directly from `proj` (`|proj[3][2]| / max(clip.w^2, 1e-6)` under perspective projections where `|proj[2][3]| > 0.5`, and `|proj[2][2]|` under orthographic projections), bounding the step to `min(4.0e-6, max(0.01 * dz_dd, 5.0e-7))` and clamping `clip.z` to `[0, clip.w]`. Clip `x`, `y`, and `w` remain untouched, guaranteeing zero XY raster shift, zero corner cracking, and zero dependence on vertex normal orientation.
- **Zero-size-growth uniform encoding across all built-in pipelines**:
  - `PBRMaterial.DepthLayer` and `PBRDrawUniform.DepthLayer` encode IEEE-754 `float32` bits into the previously reserved `visibility.w` word at byte offset `188` (`PBRDrawUniformSize` remains `224` bytes, writing `0` when `DepthLayer == 0`), evaluated automatically in `LitPBR*`, `LitPBRColored*`, `LitPBRSkinned*`, `ClusteredLitWGSL`, and `ClusteredFallbackWGSL`.
  - `Material.DepthLayer` and `MaterialUniforms.DepthLayer` encode IEEE-754 `float32` bits into `visibility.w` at byte offset `76` (`MaterialUniformSize` remains `80` bytes and `ExtendedMaterialUniformSize` remains `112` bytes), expose binding `0` to `gpu.StageVertex | gpu.StageFragment` in `MaterialBindGroupLayout` and `ExtendedMaterialBindGroupLayout`, and apply automatically in `Material*`, `MaterialIBL*`, `MaterialSkinned*`, and `ExtendedMaterial*`.
  - `UnlitMaterial.DepthLayer` encodes into `params.w` at byte offset `28` (`UnlitUniformSize` remains `32` bytes) and applies in `UnlitWGSL`.
- **Lossless 64 KiB `StaticMaterialPalette` packing (`pkg/render3d/static_mega_batch.go`)**: `StaticPaletteSlot.DepthLayer` (`EffectiveDepthLayer` falling back to `Material.DepthLayer`) quantizes layers in `1/16` increments across `[-16, 16]` alongside `IOR` (`[1, 15]`) in `extra_params.w` as `ior + round(layer * 16) * 32`, keeping `StaticPaletteSlotSize` at `64` bytes (`64 KiB` for `1024` slots) and leaving `extra_params.w == ior` unchanged when `DepthLayer == 0` while keeping `CustomTag` (`pbr_params.w`) completely free for caller shaders. `StaticPaletteWGSLAt` emits `static_palette_depth_layer(entry)` and `static_palette_ior(entry)`.

## Alternatives considered

- **Hardware rasterizer `DepthBias` / `DepthBiasSlopeScale` per pipeline**: supported by hardware rasterizers for shadow maps and dedicated decal passes, but fixed per `gpu.Pipeline`. Resolving 3–4 architectural layers inside `StaticMegaBatch` or `GPUMaterial` draws would require duplicating pipelines and splitting merged draw calls by depth layer, defeating static mega-batching.
- **Displacing vertex positions along vertex normals**: mutates screen-space XY silhouettes, cracks mitered 90-degree corners where adjacent face normals diverge, and inverts layering whenever procedural or CAD-exported box meshes carry inward-facing vertex normals.
- **Growing `StaticPaletteSlotSize` from 64 B to 80 B for a fifth `vec4<f32>`**: `1024 * 80 B = 80 KiB` exceeds the `64 KiB` portable WebGPU / WebGL 2 uniform-buffer binding limit, which would force halving `MaxStaticPaletteSlots` from `1024` to `819`. Packing `1/16`-step layers with `IOR` in `extra_params.w` preserves all `1024` slots, full `CustomTag` range, and `> 9000` float32 ULPs of floor-boundary margin.

## Verification

`pkg/render3d/depth_layer_test.go` (`TestDepthLayerValidationAndEncoding`, `TestApplyDepthLayerProjectionsAndScreenInvariance`, `TestCoplanarDepthLayerStaticMegaBatch`, `TestCoplanarDepthLayerBuiltInPipelines`, `BenchmarkApplyDepthLayer`) and `ExampleApplyDepthLayer` in `pkg/render3d/example_test.go` verify validation bounds, zero-value uniform byte preservation, screen-XY invariance across perspective and orthographic projections, close-up (`<= 4e-6` NDC) and far-horizon (`>= 4.5e-7` NDC at 500 m) step bounds, lossless `IOR` + `DepthLayer` recovery inside a single merged `StaticMegaBatch` draw call, and coplanar Z-fighting elimination under `CompareLess` across `LitPBRPipeline`, `MaterialPipeline`, and `UnlitPipeline` via `go tool nsgo test ./pkg/render3d` and `go tool nsgo check -target macos,windows,linux,android,web ./pkg/render3d/...`.

## Consequences

- **Benefits**: eliminates Z-fighting across coplanar materials in `LitPBR*`, `ClusteredLit*`, `Material*`, `ExtendedMaterial*`, `UnlitWGSL`, and single-draw `StaticMegaBatch` passes with zero vertex modifications, zero uniform-block growth, zero XY screen distortion, and deterministic parity across hardware backends and `gpu.NewSoftwareRenderer`.
- **Costs**: `DepthLayer` orders distinct materials (or distinct draw uniforms / palette slots); two coplanar triangles that share the exact same material slot and draw uniform receive the same depth bias and still require non-overlapping source geometry. `StaticPaletteSlot` clamps `IOR` to `[1, 15]` and quantizes `DepthLayer` to `0.0625` increments.
