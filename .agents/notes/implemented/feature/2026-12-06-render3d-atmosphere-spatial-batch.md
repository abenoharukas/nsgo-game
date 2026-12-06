# Agent Note: Procedural 24h SkyDome/Atmosphere, CSMWGSLAt, large-scene spatial batching, and half-res SSAO

Status: implemented

## Problem

Rendering large static 3D scenes (hundreds of materials and tens of millions of triangles from city-scale glTF/GLB assets) with real-time cascaded shadows and 24-hour outdoor lighting hit four engine gaps in `pkg/render3d`:

1. **No built-in procedural 24-hour sky and atmosphere**: callers wanting time-of-day lighting (dawn, day, sunset, blue hour, night) with matching sky dome, hemisphere IBL, Mie sun glow, and aerial fog had to hand-author uniforms and WGSL or bake cubemaps per hour (see [skybox and IBL](2026-11-24-render3d-skybox-and-ibl.md)).
2. **WebGPU 4-bind-group limit with custom textured CSM shaders**: `CSMWGSLForGroup` always binds CSM uniforms, shadow atlas, and sampler at bindings `0, 1, 2` of a dedicated bind group (see [CSM](2026-11-24-render3d-csm.md)). When group 0 holds camera, group 1 holds lights, group 2 holds per-draw transforms/materials, and group 3 already holds material textures and atmosphere uniforms, there is no free group left for CSM.
3. **CPU and frustum-culling bottlenecks on merged city meshes**: offline-exported GLBs frequently merge city-spanning layers into single world-wide meshes whose AABBs always pass frustum culling, and issuing thousands of individual `CascadedShadowMap.DrawCaster` calls per cascade exhausts `MaxCasters` and spends milliseconds in per-draw uniform writes.
4. **Full-resolution SSAO pixel cost on high-DPI targets**: `SSAOPass` (see [post-processing](2026-11-24-render3d-post-processing.md)) always ran raw AO and bilateral blur at full render-target resolution, costing 4× the fragment work on Retina/4K targets where half-resolution AO with bilinear upsampling is visually indistinguishable.

## Decision

We extend `pkg/render3d` with four focused, backward-compatible capabilities:

- **24-hour procedural atmosphere and `SkyDome`** (`pkg/render3d/sky_atmosphere.go`): `SampleAtmosphere(hour)` cyclically interpolates five calibrated keyframes (`DefaultAtmospherePresets`: dawn, day, sunset, blue hour, night) into an `AtmosphereState` with unit `SunDir`, zenith/horizon/ground colors, hemisphere IBL terms, Mie sun glow, aerial fog, exposure, and `NightGlow` (`0` in daytime, `> 0` at night). `EncodeAtmosphereUniform` packs the 192-byte GPU uniform (`AtmosphereUniformSize`). `NewSkyDome` manages the uniform buffer and fullscreen 3D sky pipeline, accepting `SkyDomeOptions.SampleCount` so it draws directly into single-sampled or MSAA targets (`NewMSAATarget`), and exposes `SkyDome.Buffer()` for scene shaders via `AtmosphereWGSLAt(group, binding)` (`aces_tonemap`, `sample_sky_dir`, `eval_hemisphere_ibl`, `apply_aerial_fog`).
- **Binding-offset CSM WGSL helper** (`pkg/render3d/csm.go`): `CSMWGSLAt(group, baseBinding uint32)` emits the CSM uniform, depth texture, and comparison sampler at `baseBinding`, `baseBinding+1`, and `baseBinding+2` of `group`, allowing custom shaders to pack textures, atmosphere, and CSM inside group 3. `CSMWGSLForGroup(group)` delegates to `CSMWGSLAt(group, 0)`.
- **Large static-scene spatial batching** (`pkg/render3d/spatial_batch.go`):
  - `SplitMeshSpatialXZ(mesh, localMin, localMax, cellSize, minTris)` buckets triangles by XZ centroid into compact `SpatialChunk` meshes with remapped vertex attributes (`Positions`, `Normals`, `UVs`) and tight per-chunk AABBs; small meshes below `minTris` pass through untouched.
  - `BuildStaticShadowGrid(cx, dev, sources, cellSize, retained)` pre-transforms and merges static shadow-casting meshes into world-space XZ depth-only GPU cells (`StaticShadowGrid`). `DrawCascade(csm, pass, lightViewProj)` frustum-culls each cell AABB and submits visible cells with an identity matrix, eliminating per-object uniform writes during CSM passes.
  - `VisibleByScreenRatio(center, radius, eye, minRatio, minDist)` provides cheap projected-size culling for small props and foliage.
- **Half-resolution SSAO option** (`pkg/render3d/post3d.go`): `SSAOConfig.HalfRes` allocates the raw AO and bilateral blur targets at `max(1, width/2) × max(1, height/2)` (and preserves half-res dimensions across `Resize`), while the composite pass bilinearly samples the half-res AO map at full output resolution. Zero value (`false`) preserves full-resolution behavior.

## Alternatives considered

- **Expanding `MaxBindGroups` or forcing every custom shader through `LitPBRCSMPipeline`**: Rejected. WebGPU's guaranteed baseline is 4 bind groups; `CSMWGSLAt(group, baseBinding)` solves group packing portably across Metal, Vulkan, D3D12, WebGPU, and WebGL 2 without changing backend limits.
- **Instanced dynamic-buffer shadow submission instead of pre-merged world-space cells**: Considered, because instancing avoids duplicating static vertex positions. Rejected for large static city layers because offline GLBs often merge thousands of non-instanced static primitives with distinct transforms; baking them into world-space XZ cells reduces both draw count and per-cascade CPU work to O(visible cells) with zero per-frame buffer writes.
- **Baking procedural cubemaps every time the hour changes**: Rejected. Re-baking a 6-face cubemap and SH irradiance on every slider drag stalls interactive 24h scrubbing; a 192-byte analytic atmosphere uniform updates in microseconds per frame.

## Consequences

- **Benefits**: Callers can combine textured PBR, 24h procedural sky/IBL/fog, CSM shadows, MSAA, and half-res SSAO within 4 bind groups, and cut static CSM draw calls on multi-million-triangle scenes by an order of magnitude.
- **Costs**: `BuildStaticShadowGrid` duplicates static shadow-caster vertex positions in GPU memory (positions + indices only, no normals/UVs) in exchange for minimal per-frame shadow CPU cost. `SSAOConfig.HalfRes` slightly softens 1-pixel micro-creases compared to full-res SSAO, which is opt-in and off by default.
- **Compatibility**: All additions are strictly additive with zero-value backward compatibility across existing `render3d` callers, `CSMWGSLForGroup`, and `SSAOConfig`.
