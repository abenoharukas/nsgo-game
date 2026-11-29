# Agent Note: Entity component change journal

Status: implemented

## Problem

Component stores exposed values but did not tell systems which values were added, changed through pointers, or removed since an observation point.

## Decision

`World` keeps a monotonic change tick and an ordered journal keyed by component type and entity. `Set`, `Mut`, `MarkChanged` and `Remove` record changes. `AddedSince`, `ChangedSince`, `RemovedSince` and `EachChange` expose deterministic callbacks without changing existing `Each*` queries.

## Alternatives considered

Per-system dirty flags would duplicate state and miss writes through pointers. A global callback registry would make observers order-dependent and harder to replay. The journal keeps one source of truth and lets each reader retain its own tick.

## Consequences

Systems can process incremental component work and removals while existing callers remain compatible. The current slice leaves scheduler-owned per-system cursors, snapshot change state and system-set integration for follow-up work. The journal is retained until the world is cleared or reset.
