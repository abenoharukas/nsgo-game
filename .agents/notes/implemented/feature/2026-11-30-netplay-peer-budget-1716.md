# Agent Note: Netplay peer budget observability

Status: implemented

## Problem

ServerWorld already enforced a per-peer token bucket, but diagnostics could not inspect the configured rate without reaching into replication internals.

## Decision

Expose `PeerBudget` as a read-only snapshot of the configured bytes-per-second and tick rate while retaining whole-snapshot deferral and cumulative deferred statistics.

## Alternatives considered

- Exposing mutable budget state would allow callers to corrupt token accounting.
- Duplicating configuration in game code would drift from the scheduler's actual rate.

## Consequences

Monitoring and tests can report effective bandwidth configuration without changing wire behavior or replication versions.

## Verification

Focused test covers unlimited defaults and configured budget round trips.
