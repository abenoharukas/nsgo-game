# Agent Note: Canvas-facing postfx effect nodes

Status: implemented

## Problem

`postfx.View` accepts CPU pixel buffers, while the game's sprite, tilemap, scene, particle and text packages draw into `core.Canvas`. Those canvas children had no postfx entry point.

## Decision

`postfx.Over` and `postfx.OverScreen` expose the canvas and whole-surface shapes using `core.ShaderEffect` and `core.ScreenEffect`. They preserve child nodes and the effect target's layout and input behavior. The nodes deliberately leave `Program` unset until NSGo exposes a Kage-compatible shader bridge, because the current core API accepts WGSL while `postfx.Chain` compiles Kage.

## Alternatives considered

- Convert every Kage chain to WGSL in this repository: rejected because the Kage compiler and core shader contract belong to NSGo and duplicating them would create a second incompatible compiler.
- Rasterize canvas children through a CPU image: rejected because it discards the GPU canvas path and cannot preserve normal child input and layout behavior.

## Consequences

Games can adopt a stable canvas-facing API now and receive unchanged children on current cores. The visible post-processing remains available through `View` for pixel buffers until the upstream Kage bridge is available.
