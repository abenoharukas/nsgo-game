# Agent Note: draw counters for 2D drawing

Status: implemented

## Problem

The debug overlay, `game_perf_readout` and the editor profiler could show draw calls only when every game maintained its own counters. None of the 2D drawing packages recorded what they submitted, so the cost of a batch that broke on one mirrored sprite or one tinted tile stayed invisible.

## Decision

`sprite.DrawCounter` is the one counter type, defined in the package that produces the submissions rather than in `gamedebug`: `gamedebug` imports `sprite`, so a counter there would close an import cycle. `Batch`, `Tilemap`, `Scene` and `Emitter` each take it as their `Stats` field, and `Scene.Draw` attaches its counter to batches and tilemaps that have none for that call, so one counter covers a whole scene without per-item game code.

The counter records `AtlasCalls`/`AtlasSprites`, `SingleCalls`, `LayerCalls` and a reasons map. `Atlas(n)`, `Single(reason)`, `BreakReason(reason)` and `Layer()` add to it, `Totals()` derives draw calls, items and batches for the overlay and MCP readouts, and `Reset()` clears it per frame while keeping the map. Reasons are what each source can observe: sprite batches report `tint`, `blend`, `mask`, `effect`, `mirror`, `unevenScale`, `alphaChange` and `lone`; tilemap layers add `imageChange` where a run is cut at a different tileset image and count cached layers, chunks and image layers as `LayerCalls`; particle emitters report their particles' sprite reasons through their batch.

`gamedebug.Options.DrawCounter` displays the counts and a `breaks:` line sorted by frequency without game aggregation, and `mcp.Config.DrawCounter` or `Overlay.DrawCounter()` adds `draw_break_reasons` to `game_perf_readout`. Release builds use a build-tagged no-op `DrawCounter` whose methods do nothing, so shipped games keep the same struct shape without the counting work.

## Alternatives considered

A counter owned by `gamedebug` was rejected because `gamedebug` already imports `sprite` and the cycle would move the problem rather than solve it. Always-on counters were rejected because release builds and steady-state rendering should not pay for diagnostics. Requiring a game-owned callback was rejected because it recreates the missing accounting burden. Reporting only totals, without reasons, was rejected because the reason a batch broke is what tells an author what to change.

## Consequences

Games and examples attach a counter only in development builds; `examples/caverun` and `examples/starburst` do so behind `gamedebug.Enabled()`, and release builds compile both the wiring and the counter methods to no-ops. Tests cover mirrored sprites, alpha changes, tilemap atlas runs and image changes, cached layers, scene propagation, particles and zero steady-state allocations. The per-frame draw path pays only nil checks when no counter is attached.
