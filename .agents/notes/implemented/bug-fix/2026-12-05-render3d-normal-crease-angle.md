# Agent Note: Preserve creases when generating smooth mesh normals

Status: implemented

## Problem

`render3d.Mesh.GenerateNormals` accepted a crease-angle argument but ignored it, so smooth CSG meshes could only average all incident faces or remain entirely flat. The missing split made it impossible for callers to preserve sharp edges while smoothing nearby faces.

## Decision

`GenerateNormals` treats a positive angle as a degree threshold for indexed meshes. Incident faces whose normals fall beyond the threshold are assigned separate vertex copies, with all optional per-vertex attributes copied alongside positions. Each resulting vertex receives an area-weighted normal for its face group. The existing behavior remains for non-indexed meshes, zero angles, and flat shading.

## Alternatives considered

- Requiring callers to duplicate vertices before calling `GenerateNormals` would preserve the old implementation but leave the documented angle parameter ineffective.
- Rebuilding all indexed geometry into non-indexed triangles would simplify grouping but increase memory use and discard useful vertex sharing even when no crease exists.

## Consequences

Indexed meshes can now express auto-smoothing through one API call. Sharp-edge meshes may gain vertices, and callers that depend on stable topology should account for that when passing a positive angle. Tests cover both splitting and averaging paths.
