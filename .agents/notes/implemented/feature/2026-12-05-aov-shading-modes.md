# Agent Note: Auxiliary renderer shading modes

Status: implemented

## Problem

The scene renderer exposed only lit and unlit output, which prevented deterministic depth, normal, and object-ID auxiliary passes for headless scene inspection and compositing.

## Decision

The renderer exposes depth, normal, and object-ID modes through the existing `Shading` API. Each mode uses the same alpha-cutout and visibility-dither rules as unlit output, skips scene lighting and sky rendering, and has storage-buffer and uniform-buffer shader variants. Object IDs use an FNV-1a-derived 24-bit color computed only from the drawable object ID. Depth uses a configurable linear view-depth range with near and far defaults of 0.1 and 1000.

## Alternatives considered

Keeping auxiliary passes in downstream applications would duplicate shader and object-ID logic and would not provide deterministic behavior across consumers. Extending the existing lit shader with runtime branches would retain unnecessary lighting dependencies in passes that explicitly ignore lighting.

## Consequences

`Renderer.SetShading` and `RenderImageOptions.Shading` callers can request `depth`, `normal`, or `id`, and the CLI accepts those names. `ObjectIDColor` gives callers the inverse mapping helper for known IDs. Terrain and foliage shader variants remain on the existing lit and unlit paths and need a follow-up to produce matching auxiliary passes.
