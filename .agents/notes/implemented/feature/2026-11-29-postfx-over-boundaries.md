# Agent Note: Postfx canvas boundary contracts

Status: implemented

## Problem

`postfx.View` only accepts an image frame, so GPU-backed child nodes cannot name
an effect boundary even though the package already defines reusable chains.
NSGo's current shader API does not expose Kage subtree capture or screen effects.

## Decision

Add `postfx.Over` and `postfx.OverScreen` as stable boundary contracts. `Over`
preserves child layout and input routing on current targets, while retaining the
chain and uniform fields for a future subtree-capture backend. `OverScreen`
marks a whole-surface boundary and remains inert until NSGo supplies a compatible
screen-effect path.

## Alternatives considered

- Replacing `View` with an image-only workaround was rejected because it still
  requires every game to rasterize its own GPU scene.
- Implementing Kage capture in this repository was rejected because NSGo owns the
  renderer and currently accepts WGSL for its shader-effect types.

## Consequences

Games can adopt one postfx boundary API before target support lands, and child
input remains usable on existing targets. Actual GPU capture and visual output
remain dependent on nsgo#2686.
