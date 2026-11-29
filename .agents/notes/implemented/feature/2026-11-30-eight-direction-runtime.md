# Agent Note: eight-direction movement runtime

Status: implemented

## Problem

The input behavior schema described eight-direction movement but runtime callers had no reusable deterministic transition for it.

## Decision

The input behavior schema already described `eight_direction` but had no reusable runtime step. `StepEightDirection` now provides a pure fixed-step transition over a small `EightDirectionState`. It normalizes and quantizes the input vector, accelerates toward the configured maximum speed, and decelerates toward rest when input is released. The function validates finite inputs and the schema's four/eight direction constraint so malformed authored settings fail before movement runs.

The API does not own input bindings, scene mutation, or persistence. A game or `BuiltScene` integration can provide those policies while using the same deterministic transition in tests and playback.

## Alternatives considered

Putting movement state in scene or input packages would couple the transition to platform bindings and persistence. A pure step keeps simulation and playback deterministic while callers own integration.

## Consequences

Games can reuse the same fixed-step movement behavior in runtime and tests. Input binding and scene integration remain caller responsibilities.
