# Agent Note: Reserve the deterministic simulation track format

Status: implemented

## Problem

Cutscenes had no built-in format for a physics replay. A runtime could not distinguish a future seekable simulation track from arbitrary custom data, and malformed durations or pose fields would pass strict decoding.

## Decision

The format reserves `kind: simulation` as a 3D-only track with no target. Clips contain only timing and the optional `hold` flag, cannot overlap, and are capped at 60 seconds to bound fixed-step replay work. The schema and parser reject unsupported fields with field-path errors.

## Alternatives considered

- A namespaced custom track would avoid changing the core schema but would make simulation cutscenes non-portable and bypass shared validation.

## Consequences

Cutscene tools can validate and round-trip simulation clips before the physics world binding and snapshot replay runtime is added. The 60-second cap is an explicit format contract for the eventual 60 Hz evaluator.
