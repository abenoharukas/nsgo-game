# Agent Note: Deterministic game-time clock

Status: implemented

## Problem

Games independently count in-game minutes and roll seasons, making schedules and save/replay behavior inconsistent.

## Decision

`pkg/gametime.Clock` advances from explicit fixed durations, exposes a value date, rolls configured season lengths, and supports skipping to a sleep hour.

## Alternatives considered

Using wall-clock timestamps would make simulation and replay depend on device time. Coupling the clock to `game.Loop` would prevent deterministic unit use and sleep skips.

## Consequences

Schedules and lighting systems can consume one shared deterministic date. YAML event schedules, snapshots, and day-night gradients remain follow-up work.
