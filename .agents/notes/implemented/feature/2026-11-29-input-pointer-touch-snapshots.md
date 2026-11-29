# Agent Note: Input pointer and touch snapshots

Status: implemented

## Problem

Games duplicated pointer and touch state beside `input.Actions`, so coordinate mapping and touch ordering could diverge from action bindings.

## Decision

`Actions.Pointer` returns the latest mouse position through `MapPoint`, and `Actions.Touches` returns current touches sorted by ID into a caller-provided slice. These accessors reuse the existing callback state without adding a second event owner.

## Alternatives considered

Keeping per-game view handlers duplicates coordinate transforms and breaks a single input ownership model. Returning map iteration order would make touch processing nondeterministic.

## Consequences

Games can read pointer and touch state from `Actions` with stable coordinates and ordering. Wheel accumulation, sub-step latches and replay serialization remain later extensions.

## Verification

Targeted input tests and `go tool nsgo check` cover the new accessors and existing touch handling.
