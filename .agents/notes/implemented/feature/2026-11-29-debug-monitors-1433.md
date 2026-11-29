# Agent Note: Named debug monitors

Status: implemented

## Problem

The profiler exposed only fixed metrics and had no bounded history model for game-defined monitor series.

## Decision

Add `debug.Monitors` with named units, sample callbacks, bounded history and deterministic name-sorted series snapshots.

## Alternatives considered

- Unbounded metric slices would grow indefinitely during long sessions.
- Logging samples loses graphable history and requires parsing text.

## Consequences

Profiler and MCP integrations can consume stable monitor series. Built-in source adapters, trace export and editor panels remain follow-up work.
