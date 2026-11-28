# Agent Note: Ordered peer broadcast groups

Status: implemented

## Problem

Room and team fan-out required callers to copy a member slice and issue one transport send per peer, obscuring failed peers and losing deterministic membership order.

## Decision

`netplay.SendMany` accepts an ordered peer slice and returns failed IDs plus the first error. A transport may implement `Multicaster` for a batch path, while the helper preserves a deterministic per-peer fallback. `gameserver.Group` owns an ordered set with idempotent Add and Remove operations, and `Room.Broadcast` broadcasts its current members with optional exclusions.

## Alternatives considered

- Use `PeerBroadcast` for every group: rejected because it cannot target subsets or exclude the sender.
- Return only the first send error: rejected because callers need to remove or retry the specific unavailable peers.

## Consequences

Games can broadcast to rooms and teams through one stable API with deterministic order and failed-peer visibility. Existing transports keep their behavior through the fallback, while future transports can add an efficient batch implementation without changing callers.
