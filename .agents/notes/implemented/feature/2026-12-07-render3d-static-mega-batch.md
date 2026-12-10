# Agent Note: Static mega-buffer palette batcher and multi-stage spatial culling

Status: implemented

## Problem

`render3d.Queue` and `GPUMesh` bind one vertex/index buffer pair and one `PBRDrawUniform` per distinct mesh. Hardware instancing (`GPUMesh.DrawInstanced`) collapses draw calls only when many instances share an identical `Mesh` and material, whereas large static 3D environments (dungeons, towns, racetracks, architectural levels) often contain thousands of unique static primitives across hundreds of PBR materials—incurring thousands of `SetVertexBuffer`/`SetIndexBuffer` state changes and uniform updates per frame.

## Decision

`pkg/render3d/static_mega_batch.go` adds a general-purpose static world-space mega-buffer batcher and material palette pipeline:

- **36-byte world-space vertex format and 64 KiB material palette**: `StaticBatchVertexLayout` (`StaticBatchVertexInWGSL`) packs world position (`float32x3`), world unit normal (`float32x3`), UV (`float32x2`), and a `float32` `mat_slot` index (`StaticBatchVertexStride = 36`). `StaticMaterialPalette` (`StaticPaletteWGSLAt`) packs up to `MaxStaticPaletteSlots = 1024` 64-byte PBR entries (`BaseColor`/`Alpha`, `Emissive`/`AlphaCutoff`, `Metallic`/`Roughness`/`NormalScale`/`CustomTag`, and `Clearcoat`/`ClearcoatRoughness`/`Transmission`/`IOR`) into a 64 KiB uniform buffer that fits every backend's uniform binding limit without requiring vertex-stage storage buffers.
- **Spatial XZ bucketing, winding preservation, and 64 MiB mega-page packing**: `BuildStaticMegaBatch` validates all `StaticBatchSource` inputs up front, transforms positions and normals (`math3d.NormalMatrix`) to world space, flips triangle winding when `det(world) < 0` so `CullBack` pipelines remain watertight on mirrored instances, and groups geometry by `(Pipeline, Textures, NoSplit, CellZ, CellX, Category, Flags)` (`NoSplit: true` opts an individual source out of XZ grid splitting). Sorted batches pack into shared `DefaultStaticMegaPageBytes` (64 MiB) `StaticMegaPage` buffers with `baseVertex` baked into `uint32` indices, and `StaticBatchDraw.Draw(pass, &lastVB, &lastIB)` skips redundant buffer binds across consecutive draws on the same page.
- **Zero-allocation orthogonal culling**: `StaticMegaBatch.FilterVisible` tests each batch in order against four domain-agnostic stages: (1) view frustum (`FrustumFromMat4` by default, or `FrustumFromMat4NO` when `FrustumNO` is set), (2) per-category point-to-box distance (`AABBDistanceSq` against `CategoryMaxDist`), (3) projected screen-size ratio (`VisibleByScreenRatio` via `MinScreenRatio`, `MinScreenDist`, and optional `MaxScreenCullRadius`), and (4) `OcclusionBuffer.TestAABB` software Hi-Z occlusion. `StaticFlagPinned` exempts landmarks from distance, screen-size, and occlusion culling while keeping frustum culling; `StaticFlagSkipOcclusion` exempts wide receivers from Hi-Z tests. Surviving draw indices bucket into reusable `StaticVisibleSet` slices with zero steady-state heap allocations.

Related notes: `GPUBillboardBatch` in [2026-11-29-billboard-batch-1392](../architecture/2026-11-29-billboard-batch-1392.md) covers camera-facing quad instancing rather than arbitrary static 3D triangle meshes; `StaticPaletteSlot.DepthLayer` (`static_palette_depth_layer` and `static_palette_ior`) in [2026-12-10-render3d-coplanar-depth-layer](2026-12-10-render3d-coplanar-depth-layer.md) packs per-material coplanar depth layering alongside `IOR` inside the 64-byte slot.

## Alternatives considered

- **Hardware instancing (`GPUMesh.DrawInstanced`)**: collapses draw calls only when many instances share an identical `Mesh`. Unique architectural walls, rooms, road segments, and level geometry have distinct vertex buffers (instance count 1) while sharing texture sets and palette materials, so pre-transformed mega-buffer merging is required to eliminate VB/IB rebinds.
- **Storage-buffer material table instead of a 64 KiB uniform palette**: storage buffers in the vertex stage are unavailable or capped on WebGL 2 / GLES 3.0 fallback paths, whereas `1024 * 64 B = 64 KiB` fits inside the baseline uniform-buffer binding limit on every supported backend while covering hundreds of scene materials in a single bind.

## Verification

`pkg/render3d/static_mega_batch_test.go` and `ExampleBuildStaticMegaBatch` in `pkg/render3d/example_test.go` verify source and option validation (`ErrInvalidStaticBatch`), `StaticMaterialPalette` encoding and partial `UpdateSlot` writes, software-GPU rendering of heterogeneous materials merged into 1 draw call with `CullBack` on negative-determinant mirrored transforms, multi-page splitting at `MinStaticMegaPageBytes`, `NoSplit` vs spatially gridded sources, all four culling stages (`FrustumCulled`, `DistanceCulled`, `ScreenSizeCulled`, `OcclusionCulled` with `StaticFlagPinned` and `StaticFlagSkipOcclusion`), and zero allocations on repeated `FilterVisible` calls.

## Consequences

- **Benefits**: reduces thousands of static mesh VB/IB binds and material uniform swaps to a handful of 64 MiB page binds per frame while preserving tight per-cell frustum, distance, screen-size, and Hi-Z occlusion culling.
- **Costs**: pre-transformed world-space geometry is immutable once built (moving, skinned, or destructible objects remain on `Queue` / `GPUMesh`, or rebuild their affected `StaticMegaBatch`), and each vertex carries 36 bytes plus `uint32` indices.
