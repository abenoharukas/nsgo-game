# Agent Note: Pointer and touch sampling

Status: implemented

## Problem

Games had to track pointer and touch callbacks separately, making virtual-coordinate sampling frame-rate dependent.

## Decision

Expose `Actions.Pointer` and `Actions.Touches` snapshots using the existing mapping callback and touch state. Touch records include stable IDs and position fields.

## Alternatives considered

- Requiring each game to attach handlers duplicates state and breaks replay determinism.
- Returning raw view coordinates forces every caller to reimplement letterbox mapping.

## Consequences

Input code can read pointer/touch state during fixed steps. Wheel accumulation, latching and replay serialization remain follow-up work.
