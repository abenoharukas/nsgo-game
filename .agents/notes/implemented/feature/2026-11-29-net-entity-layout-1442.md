# Agent Note: Replicated entity layout metadata

Status: implemented

## Problem

Replication state had no shared metadata for per-field sync cadence or interpolation modes.

## Decision

Add `EntityLayout` and `FieldLayout` with explicit sync and interpolation enums plus periodic `Every` ticks. Existing built-in component layouts remain unchanged.

## Alternatives considered

- Packing all fields into opaque Props prevents field-level delta and interpolation policy.
- Boolean flags cannot express spawn-only or never-synced fields cleanly.

## Consequences

Generated codecs and client interpolation can consume stable layout intent. Wire encoding, generated code and server/client integration remain follow-up work.
