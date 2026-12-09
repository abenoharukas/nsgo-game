# Agent Note: CSMWGSLAt, large-scene spatial batching, and half-res SSAO

Status: implemented

## Problem

Rendering large static 3D scenes (hundreds of materials and tens of millions of triangles from city-scale glTF/GLB assets) with real-time cascaded shadows and SSAO hit three engine gaps in `pkg/render3d`:

1. **WebGPU 4-bind-group limit with custom textured CSM shaders**: `CSMWGSLForGroup` always binds CSM uniforms, shadow atlas, and sampler at bindings `0, 1, 2` of a dedicated bind group (see [CSM](2026-11-24-render3d-csm.md)). When groups `0, 1, 2` hold camera, lights, and per-draw data, and group `3` already holds material textures, there is no free group left for CSM.
2. **CPU and frustum-culling bottlenecks on merged static meshes**: offline-exported GLBs frequently merge city-spanning layers into single world-wide meshes whose AABBs always pass frustum culling, and issuing thousands of individual `CascadedShadowMap.DrawCaster` calls per cascade exhausts `MaxCasters` and spends milliseconds in per-draw uniform writes.
3. **Full-resolution SSAO pixel cost on high-DPI targets**: `SSAOPass` (see [post-processing](2026-11-24-render3d-post-processing.md)) always ran raw AO and bilateral blur at full render-target resolution, costing 4× the fragment work on Retina/4K targets where half-resolution AO with bilinear upsampling is visually indistinguishable.

## Decision

We extend `pkg/render3d` with three focused, backward-compatible rendering primitives:

- **Binding-offset CSM WGSL helper** (`pkg/render3d/csm.go`): `CSMWGSLAt(group, baseBinding uint32)` emits the CSM uniform, depth texture, and comparison sampler at `baseBinding`, `baseBinding+1`, and `baseBinding+2` of `group`, allowing custom shaders to pack material textures and CSM inside group 3. `CSMWGSLForGroup(group)` delegates to `CSMWGSLAt(group, 0)`.
- **Large static-scene spatial batching** (`pkg/render3d/spatial_batch.go`):
  - `SplitMeshSpatialXZ(mesh, localMin, localMax, cellSize, minTris)` buckets triangles by XZ centroid in deterministic `(gz, gx)` cell order into compact `SpatialMeshChunk` meshes with remapped vertex attributes (`Positions`, `Normals`, `UVs`, `Colors`, `Tangents`, `UV2s`) and tight per-chunk AABBs; small meshes below `minTris` pass through untouched.
  - `BuildStaticShadowGrid(cx, dev, sources, cellSize, retained)` pre-transforms and merges static shadow-casting meshes in deterministic `(gz, gx)` order into world-space XZ depth-only GPU cells (`StaticShadowGrid`, released via `Close()`). `DrawCascade(csm, pass, lightViewProj)` frustum-culls each cell AABB and submits visible cells with an identity matrix, eliminating per-object uniform writes during CSM passes. `StaticShadowGrid` is a thin wrapper over a `StaticDepthGrid` (below), so the shadow path and other depth-only passes share one baking and culling implementation.
  - `BuildStaticDepthGrid(cx, dev, sources, opts)` is the general form of that bake for any depth-only pass (depth prepass, custom shadow maps). `StaticDepthGridOptions` adds `MinTriangleArea`, which drops world-space triangles too small to matter for depth (bevels, trim) before they cost GPU memory, and `WorldBounds`, which keeps only triangles whose centroid lies inside an AABB. A zero `World` is treated as identity, which also applies to `StaticShadowGrid`. `ForEachVisible(viewProj, frustumNO, fn)` culls the cells and hands each visible `StaticDepthCell` to the caller, which issues the draw itself; `frustumNO` selects `[-1, 1]` clip-Z plane extraction for OpenGL-style projections. `FilterStaticDepthSources(sources, filter)` turns `StaticBatchSource` entries (shared with `BuildStaticMegaBatch`) into depth sources by required and excluded flags, excluded pipelines and a minimum world-space AABB diagonal, so a game keeps one list of static sources for both its color and depth passes.
  - `VisibleByScreenRatio(center, radius, eye, minRatio, minDist)` provides cheap projected-size culling for small props and foliage.
- **Half-resolution SSAO option** (`pkg/render3d/post3d.go`): `SSAOConfig.HalfRes` allocates the raw AO and bilateral blur targets at `max(1, width/2) × max(1, height/2)` (and preserves half-res dimensions across `Resize`), while the composite pass bilinearly samples the half-res AO map at full output resolution. Zero value (`false`) preserves full-resolution behavior.

## Alternatives considered

- **Expanding `MaxBindGroups` or forcing every custom shader through `LitPBRCSMPipeline`**: Rejected. WebGPU's guaranteed baseline is 4 bind groups; `CSMWGSLAt(group, baseBinding)` solves group packing portably across Metal, Vulkan, D3D12, WebGPU, and WebGL 2 without changing backend limits.
- **Instanced dynamic-buffer shadow submission instead of pre-merged world-space cells**: Considered, because instancing avoids duplicating static vertex positions. Rejected for large static city layers because offline GLBs often merge thousands of non-instanced static primitives with distinct transforms; baking them into world-space XZ cells reduces both draw count and per-cascade CPU work to O(visible cells) with zero per-frame buffer writes.

- **A separate depth grid type beside `StaticShadowGrid`, each with its own bake**: Considered, because it would leave `StaticShadowGrid` untouched. Rejected: the two bakes are the same transform, bucket and upload loop, and two copies drift. `StaticShadowGrid` keeps its signature and wraps the depth grid instead.
- **Clipping `WorldBounds` by triangle-AABB overlap instead of the centroid**: Considered, because it never drops a triangle that straddles the boundary. Rejected: cells already bucket triangles by centroid, so the centroid test matches the cell a triangle lands in, costs one point test, and a straddling triangle is kept or dropped whole rather than split.
- **Filtering small geometry only per source (`MinBoundsDiag`)**: Kept as an option, but not enough alone, because merged GLB primitives carry large structural faces and tiny bevel triangles in the same mesh. `MinTriangleArea` filters per triangle in world space, so scaled instances are judged by their real size.

## Consequences

- **Benefits**: Custom shaders can combine textured PBR and CSM within 4 bind groups, static CSM draw calls on multi-million-triangle scenes drop by an order of magnitude, and high-DPI SSAO fragment work drops by 4×.
- **Costs**: `BuildStaticShadowGrid` duplicates static shadow-caster vertex positions in GPU memory (positions + indices only, no normals/UVs) in exchange for minimal per-frame shadow CPU cost. `SSAOConfig.HalfRes` slightly softens 1-pixel micro-creases compared to full-res SSAO, which is opt-in and off by default.
- **Depth filtering is lossy by design**: `MinTriangleArea` and `WorldBounds` remove geometry from the depth grid, so a too-large threshold opens light leaks or holes in a depth prepass; both are off at their zero values.
- **Compatibility**: All additions are strictly additive with zero-value backward compatibility across existing `render3d` callers, `CSMWGSLForGroup`, and `SSAOConfig`.
