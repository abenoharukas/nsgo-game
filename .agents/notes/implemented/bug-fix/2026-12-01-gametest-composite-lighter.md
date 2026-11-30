# Agent Note: Replay additive canvas compositing in RenderOps

Status: implemented

## Problem

`gametest.RenderOps` ignored `DrawComposite`, so additive effects recorded with `CompositeLighter` were replayed as source-over and produced different golden pixels from the runtime canvas.

## Decision

The replay state carries the current `core.CompositeOp` through Save and Restore. Raster helpers receive that state and use clamped premultiplied channel addition for `CompositeLighter`. Source-over remains the default and fallback for the other composite modes.

## Alternatives considered

- Implement every Porter-Duff and blend mode in one change: rejected because the remaining modes require separate coverage and blend semantics and would make a focused additive regression harder to review.
- Report unsupported composites as an error: rejected because `RenderOps` has no error return and changing it would break existing callers.

## Consequences

Additive glows and flashes now match deterministic rendering expectations. Existing callers keep the same API and source-over behavior. Unsupported modes remain documented fallback behavior and can be implemented incrementally.
