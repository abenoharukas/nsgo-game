# Agent Note: Render3D instance vertex layout

Status: implemented

## Problem

`render3d.Queue` and `world3d` already group repeated transforms, but callers had no shared vertex-buffer contract for drawing those groups with one mesh draw. Per-instance color and custom shader data also had no deterministic representation.

## Decision

`render3d.InstanceBuffer` uses a fixed 84-byte little-endian record. Bytes 0–63 hold a column-major `mat4x4<f32>`, bytes 64–67 hold RGBA8 color in packed `core.Color` order, and bytes 68–83 hold a `vec4<f32>` custom value. The model occupies vertex locations 3–6, color is location 7, and custom data is location 8 with `StepInstance`. Slot 0 remains `MeshVertexLayout`.

`InstanceBuffer.Write` and `Upload` reuse scratch storage and grow the GPU vertex buffer geometrically. `GPUMesh.DrawInstanced` binds slot 1 and records one indexed or non-indexed instanced draw. `MultiMesh` provides a value-shaped convenience input with optional colors, custom data and a visible prefix. Missing color defaults to white and missing custom data to zero.

## Alternatives considered

- Reusing the particle 40-byte billboard record would omit a full model matrix and custom data, so it cannot represent arbitrary mesh instances.
- Keeping one uniform per instance would preserve old pipelines but would retain the per-object bind and draw overhead that instancing is intended to remove.
- Packing color as four float32 values would simplify CPU encoding but increase bandwidth and diverge from the RGBA8 contract in the issue.

## Consequences

The layout can be shared by future instanced material and shadow pipeline variants, and CPU packing is deterministic for golden tests. The current slice does not retrofit scenemodel renderers or existing PBR pipeline variants, so callers must provide a pipeline whose vertex buffers include `InstancedMeshLayout`.
