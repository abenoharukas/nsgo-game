# Agent Note: Runtime memory and asset budgets

Status: implemented

## Problem

This historical implementation note was missing the standard decision-record sections.

## Decision

`game.yaml` now carries `runtime.memory`, with per-platform Go soft limits and an optional GC target. `File.ApplyRuntime` applies the current target through `runtime/debug`.

`assets.Manager` enforces estimated decoded bytes at load completion, reports a typed budget error, and can release groups explicitly marked evictable when memory pressure is simulated.

## Alternatives considered

None were recorded for this historical note.

## Consequences

The implementation record now follows the repository's required format while preserving its original substance.
