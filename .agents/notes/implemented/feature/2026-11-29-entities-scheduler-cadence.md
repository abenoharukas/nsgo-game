# Agent Note: Deterministic entity-system cadence

Status: implemented

## Problem

The entity scheduler ran every system every fixed step, so expensive crowd systems paid full-rate cost even when their logic could run less often (#1727).

## Decision

`entities.Every(n)` adds an explicit per-system cadence. The scheduler runs the system on its first step, then skips it until every `n`th step, keeping its place in the topological order. The countdown and the skipped steps' summed `dt` live on the scheduler's system entry, so the cadence never depends on entity iteration order or randomness and the step path stays allocation-free. Each run receives the `dt` accumulated since the previous run, including the current step.

## Alternatives considered

Passing the current step's `dt` to a reduced-cadence system was rejected: a system that integrates movement over `dt` would advance at `1/n` of real time, which is the "agent freezes" failure the issue warns about. Letting each system keep its own modulo counter duplicates cadence logic and hides the schedule from inspection. Randomly selecting frames would break deterministic replays.

## Consequences

Systems opt in one at a time; systems without `Every` behave exactly as before. The cadence counter is not part of a world snapshot, so after loading a save a reduced-cadence system runs on the first step again. Entity filters, LOD components, per-entity accumulated `dt` and slice-aware query iteration remain follow-up work.
