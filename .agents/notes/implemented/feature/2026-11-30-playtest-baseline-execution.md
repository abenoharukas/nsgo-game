# Agent Note: Execute declared playtest baselines

Status: implemented

## Problem

Playtest YAML already declared idle, reference, and degraded policies, but the runner only preserved those declarations. Reports could therefore claim a baseline existed without running it.

## Decision

`playtest.Run` reuses its validated seeded simulation factory for baseline passes. Reference win rate comes from the configured run, idle uses the no-input profile, and degraded wraps the configured bot with reaction scaling and deterministic action dropping. Baseline outcomes are written to the report and participate in the report's passed state. `Collector.Win` and `Collector.Lose` provide explicit outcome semantics while existing finished and failed outcomes remain compatible.

## Alternatives considered

Keeping baseline declarations as metadata avoids extra simulation cost but leaves the acceptance contract unverified. A separate baseline runner would duplicate seed and recording setup. The implementation reuses `Run` with baseline declarations disabled in recursive passes.

## Consequences

Baseline checks run deterministically over the same seeds and do not write duplicate recordings. Existing playtests without declarations retain their behavior. Baseline passes add simulation work when configured.
