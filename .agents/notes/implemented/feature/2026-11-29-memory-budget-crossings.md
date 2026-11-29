# Agent Note: Memory budget crossing callbacks

Status: implemented

## Problem

`MemoryTracker` reported current over-budget state but gave asset loaders and
telemetry no event when a group first crossed its limit. Consumers had to poll
and could repeatedly report the same condition.

## Decision

`MemoryTracker.OnBudget` receives a `GroupMemory` snapshot once per upward
crossing of a group or total budget. A later crossing is eligible after usage
returns below the limit. Tracking remains advisory and never refuses an asset.

## Alternatives considered

- Calling the callback on every `Track` while over budget was rejected because
  it floods telemetry during a burst.
- Refusing the load at the budget was rejected because callers need to decide
  whether to evict, degrade quality, or continue.

## Consequences

Debug overlays and asset managers can report pressure transitions without
polling. Callback code runs after tracker mutation and should remain cheap.
Automatic asset-manager wiring remains a follow-up to this contract slice.
