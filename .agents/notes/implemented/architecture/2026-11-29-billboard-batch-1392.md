# Agent Note: Depth-tested billboard batch records

Status: implemented

## Problem

Billboards, world labels and trails were rendered through 2D canvas operations, so they could not share the 3D depth buffer or a reusable GPU instance layout.

## Decision

`BillboardInstance` captures camera-facing quad geometry and render controls, and `AppendBillboardData` packs a deterministic 64-byte record containing center, size, pivot, rotation, UV rectangle, RGBA color, alpha/depth flags and cutoff. `BillboardBatch.Validate` rejects malformed values before upload.

## Alternatives considered

- Keeping canvas-only drawing preserves no depth-tested path and still requires one operation per sprite.
- A variable-length record would complicate instanced vertex layouts and steady-state uploads.

## Consequences

Sprite3D, AnimatedSprite3D and Label3D adapters can share one instance representation. GPU pipeline binding, atlas frame selection and text rasterization remain follow-up work.
