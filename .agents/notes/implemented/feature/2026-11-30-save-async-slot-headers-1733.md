# Agent Note: Asynchronous saves and slot headers

Status: implemented

## Problem

Save slots needed metadata listing without decoding large game values and asynchronous persistence for autosaves without blocking the engine goroutine.

## Decision

Keep headers in the existing JSON envelope, expose `Headers`, and add `SaveAsync`, `LoadAsync`, and `Flush`. Values are marshaled before a save is queued, and a per-slot FIFO queue serializes worker writes so concurrent submissions preserve order.

## Alternatives considered

- A separate index file could drift from the atomically replaced save envelope.
- Unordered goroutines would let an older autosave overwrite a newer submission.

## Consequences

Existing envelopes remain readable, and callers can list headers before loading data. Async callbacks run after worker completion, and callers use `Flush` before suspension or shutdown.

## Verification

Focused async tests cover ordered same-slot saves, worker load completion, and flush waiting.
