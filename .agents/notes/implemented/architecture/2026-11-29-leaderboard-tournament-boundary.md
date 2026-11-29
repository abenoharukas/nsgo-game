# Agent Note: Tournament boundary

Status: implemented

## Problem

The self-hosted leaderboard service supports fixed boards and recurring periods but has no entrant lifecycle, attempt limits, scheduled tournament windows or round-end reward callback.

## Decision

Document tournaments as a future extension beside the existing board configuration. A later implementation must make join, attempt counting, round windows and exactly-once round-end callbacks transactional across memory, SQLite and Postgres stores.

## Alternatives considered

Treating every leaderboard period as a tournament would silently change existing reset semantics and cannot enforce entrant limits. Game-side cron jobs would race submissions and duplicate rewards on restart.

## Consequences

Current board APIs remain stable and their period behavior is explicit. Future tournament APIs have a clear lifecycle and persistence contract.

## Verification

The bilingual self-hosted leaderboard docs, changelog and note validation pass. Existing selfhost tests cover board periods and deterministic ranking behavior.
