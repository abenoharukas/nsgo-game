# Agent Note: Code-built mesh attributes

Status: implemented

## Problem

Procedural meshes had no shared storage for vertex colors, tangents or a second UV set, and callers had to generate normals privately before upload.

## Decision

`Mesh` now carries optional per-vertex colors, tangents and UV2 values with strict length validation. `GenerateNormals` accumulates triangle normals and `GenerateTangents` creates a deterministic orthogonal frame from UVs and normals.

## Alternatives considered

- Separate mesh types would force every renderer and generator to duplicate indexing and bounds logic.
- Silently padding mismatched attribute slices would hide malformed procedural geometry until GPU rendering.

## Consequences

Procedural and imported geometry can share one validated CPU representation. Extended GPU layouts, primitive generators and dynamic line buffers remain follow-up work.
