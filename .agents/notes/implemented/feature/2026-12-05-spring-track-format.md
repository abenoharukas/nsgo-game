# Agent Note: Spring track format

Status: implemented

## Problem

Cutscene files could describe two-bone IK but had no built-in representation for deterministic secondary motion on a chain of ordinary 3D scene objects. Runtime spring simulation already exists in `anim3d`, while the cutscene parser rejected a `spring` track as unknown.

## Decision

The cutscene format accepts a 3D `spring` track with `root`, `tip`, and a typed `spring` settings block. The block carries finite non-negative stiffness and radius, drag in `[0, 1]`, optional gravity and wind vectors, and spherical collider references. Clips accept easing and ease-in/ease-out blending and reject unrelated fields and `hold`. The parser marks spring tracks as 3D-only and requires a version 4+ scene. This PR covers the stable text contract and validation. Timeline simulation remains a follow-up evaluator that consumes the parsed settings.

## Alternatives considered

Registering spring as a namespaced custom track would avoid extending the schema, but it would make scene files dependent on each game's registration and prevent shared tooling from validating them. Embedding arbitrary settings under `custom` would lose field-level validation and canonical schema documentation.

## Consequences

Spring cutscene files now round-trip deterministically and fail with field paths for invalid values, missing chain endpoints, invalid colliders, mixed dimensions, or unsupported clip fields. Existing timeline playback has no spring evaluator yet, so callers that parse and play a spring track need the runtime follow-up before motion is applied.
