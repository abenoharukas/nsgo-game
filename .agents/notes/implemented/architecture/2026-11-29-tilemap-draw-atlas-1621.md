# Agent Note: Tilemap DrawAtlas batching

Status: implemented

## Problem

Tilemap layers issued one draw operation per visible tile even when neighboring tiles shared an image and compatible transform state. Large maps therefore paid avoidable draw-call overhead, while changing the default path risked altering ordering for flips, tint, animation, and projected or chunked layers.

## Decision

Add opt-in atlas batching through `Tilemap.SetAtlasBatching(true)`. Compatible visible tiles are grouped into deterministic `DrawAtlas` runs by image and transform state. Runs flush at image changes, flips, tint or opacity changes, animated frames, and other incompatible boundaries. Orthogonal, projected, and chunked layers use the same batching path, while the default remains the existing per-tile draw behavior.

## Alternatives considered

- Enable batching by default. Rejected because existing callers may depend on the legacy operation stream and because opt-in rollout allows applications to validate renderer behavior incrementally.
- Batch every visible tile regardless of state. Rejected because texture, flip, tint, opacity, and animation changes require separate draw state to preserve output ordering and appearance.
- Restrict batching to dense orthogonal layers. Rejected because projected and chunked maps are common and can share the same deterministic run construction without a separate contract.

## Consequences

- Compatible tile runs can reduce draw operations when atlas batching is enabled.
- State boundaries remain explicit, so animated, tinted, flipped, and incompatible tiles preserve their prior ordering and appearance.
- Applications must opt in and should benchmark their own maps because batching effectiveness depends on visible tile runs.

## Verification

Ran `go tool nsgo check ./pkg/tilemap`, `go tool nsgo test ./pkg/tilemap -count=1`, `go run ./tools/changelog check`, and `bun run verify-notes`.
