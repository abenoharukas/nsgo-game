# Agent Note: Fixed-step gameplay effect boundary

Status: implemented

## Problem

`pkg/stats` effects already apply atomically, refresh as one net change, expire on fixed steps and round-trip through `Sheet.Snapshot` and `Restore`, but the stats docs never described the snapshot, and the ability docs did not say where an ability's result belongs. Games wiring `EventActivated` to a buff had no documented rule for keeping the buff's steps aligned with the caster's timers under rollback and replay, which is the gap #1721 starts from.

## Decision

Document the boundary as it exists: abilities emit deterministic events, the game applies the named `stats.Effect` from `OnEvent`, and the target sheet's `Step` runs in the same `game.Loop` update as the caster's `Update`, so the caster's `State` and the sheet's `Snapshot` saved or rolled back together stay aligned. The `Apply`, `Refresh`, `Step`, `Snapshot` and `Restore` contracts are unchanged.

## Alternatives considered

Adding `kind`, `period`, `tickOnApply`, `grantTags` and `stacking` fields to the version 1 effect record ahead of their behavior (the approach in #2047) was rejected: `Parse` would accept and `Encode` would write fields that `Sheet` ignores, so an `instant` effect would still behave as a timed modifier and a period would never tick, and the schema would change without the version 2 bump #1721 calls for. Adding a second effect runtime in `ability` would duplicate stats lifetime and snapshot logic. Wall-clock durations would break pause and replay determinism.

## Consequences

Buffs and debuffs built from current effects can be driven by abilities with deterministic rollback and replay. Instant and periodic effects, stacking policies, granted tags, requirements and immunity still need the version 2 schema and sheet runtime described in #1721.

## Verification

`TestSheetSnapshotRestoreAndSavePart` in `pkg/stats/snapshot_test.go` restores a sheet two steps into a timed modifier and checks its remaining steps; existing stats tests cover atomic apply, refresh net changes and fixed-step expiry. `bun run verify-notes` and `go run ./tools/changelog check` pass on the docs and fragment.
