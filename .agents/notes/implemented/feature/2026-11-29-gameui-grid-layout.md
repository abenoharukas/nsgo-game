# Agent Note: Deterministic game UI grid layout

Status: implemented

## Problem

Game UI inventories and badge rows required hand-computed nested boxes, which drifted across reference sizes.

## Decision

`GridRects` computes row-major fixed-column cell bounds from one container rectangle, spacing and child count. Invalid columns and negative spacing normalize to safe defaults.

## Alternatives considered

- **Require every screen to hand-build HBox rows**: preserves existing widgets but duplicates wrapping math.
- **Introduce the full Grid widget immediately**: would couple the first layout primitive to focus, drawing and screen-schema changes, so the reusable geometry helper lands first.

## Consequences

Grid cell geometry is deterministic and reusable by future Go and screen-file widgets. Scroll, flow, aspect and tabs remain follow-up work.

## Verification

`TestGridRectsDeterministic` covers row-major placement and spacing. Game UI package checks pass.
