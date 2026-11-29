# Agent Note: Durable generated asset jobs

Status: implemented

## Problem

Generated candidates lived only in editor memory, so a completed paid request disappeared when the editor restarted or changed projects.

## Decision

Generation requests derive a stable ID and fingerprint from their canonical arguments and reference hashes. Queued, failed and completed jobs are recorded under `.game/generated/<request-id>/job.yaml`, with validated candidate bytes beside the record. Completed jobs are restored when a project opens, while interrupted queued or running jobs become failed without an automatic paid retry. Pick remains the only operation that writes media into the authored project tree.

## Alternatives considered

- Keeping candidates only in memory loses paid work on restart.
- Writing candidates into the project before Pick would violate the existing review and undo boundary.

## Consequences

The editor can recover completed candidates and detect changed persisted bytes through the genjob codec. Remote polling and UI recovery actions remain follow-up work for providers that expose task IDs.
