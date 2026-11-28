# Agent Note: Runtime dynamic atlas packing

Status: implemented

## Problem

Runtime DLC and generated images could not share deterministic atlas page rectangles, so callers had to draw each loose image separately.

## Decision

`DynamicAtlas` uses fixed-page shelf packing with deterministic insertion order, configurable padding and maximum frame size. Named frames can be removed and queried, while the rendering upload remains owned by the caller.

## Alternatives considered

- **Repack every page after each insertion**: improves packing density but moves existing rectangles and invalidates sprites already referencing them.
- **Accept any frame and grow pages dynamically**: simpler for callers but defeats predictable memory limits.

## Consequences

Runtime systems can reserve stable shared rectangles and reject oversized frames before upload. Pixel copying into offscreen pages and atlas-backed `sprite.Atlas` adapters remain follow-up integration work.

## Verification

`TestDynamicAtlasPacksAndReusesDeterministically` covers page placement, lookup, removal and size refusal. Sprite package checks pass.
