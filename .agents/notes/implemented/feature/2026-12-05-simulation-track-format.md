# Agent Note: Simulation track format

Status: implemented

## Problem

Timeline cutscenes had no built-in text kind for deterministic rigid-body simulation. A simulation needs a bounded clip window and must remain a 3D-only, target-less track so playback can bind a physics world independently.

## Decision

The cutscene parser accepts `kind: simulation` tracks with no track target. Clips allow `start`, `duration`, and `hold`, and durations are capped at 60 seconds to bound fixed-step replay. The format marks simulation tracks as 3D-only and rejects unrelated camera, actor, audio, animation, IK, control, and custom fields. Runtime world and body binding remains on `Scene3DTarget` and is consumed by the simulation evaluator.

## Alternatives considered

Registering simulation as a namespaced custom track would avoid a schema change, but each game would then need its own registration and tools could not validate a shared cutscene. Allowing arbitrary clip parameters under `custom` would lose duration and field-path validation.

## Consequences

Simulation cutscenes round-trip deterministically and reject unsupported or unbounded clips before playback. The parser contract is independent of the physics implementation, so a later evaluator can add snapshot caching and node write-back without changing authored files.
