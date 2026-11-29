# Agent Note: Replicated room state deltas

Status: implemented

## Problem

Games without entity-shaped state had to hand-roll full room snapshots, field diffs, and per-player visibility filtering.

## Decision

Add a provider-neutral JSON field delta package with deterministic changed/deleted paths, copied payloads, apply helpers, and a view predicate for per-player filtering.

## Alternatives considered

- Encoding arbitrary binary state would prevent inspection and stable field-level callbacks.
- Filtering after encoding could leak hidden fields into intermediate buffers.

## Consequences

Room integrations can build compact field deltas and apply them consistently while retaining ownership of schema and transport framing. Nested schema generation remains a follow-up.

## Verification

Focused test covers changed fields, view filtering, and applying a delta to a client state.
