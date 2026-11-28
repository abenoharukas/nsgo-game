# Agent Note: Replay verification metadata

Status: implemented

## Problem

Replay recordings had no binding to a build or claimed result, and the verification helper did not ensure a simulation consumed the complete recording before accepting a score.

## Decision

Version 2 recordings carry optional build and ticket identifiers plus a claimed score and state hash. `replay.Verify` validates the recording, runs the existing `Player`, requires the simulation to consume all recorded steps, and compares the claimed result with the returned score and state hash.

## Alternatives considered

Keeping result claims optional would allow a caller to treat an unclaimed replay as a verified score. Accepting a simulation that stops early could verify only a prefix of an edited run.

## Consequences

Games can bind deterministic regression and score checks to replay metadata. Server-issued ticket lifecycle, signature verification and queueing remain responsibilities of the leaderboard service that invokes the core-free verifier.

## Verification

`go tool nsgo test ./pkg/replay`, `go tool nsgo check`, and `go run ./tools/changelog check` pass.
