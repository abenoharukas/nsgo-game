# Agent Note: Economy wallet core

Status: implemented

## Problem

Client-owned balances can be edited and retries can duplicate grants without a server-owned atomic operation.

## Decision

`pkg/online/economy` provides a small concurrency-safe wallet core with versioned currency configuration, caps, atomic spends/exchanges and idempotency keys. The core has no HTTP or database dependency, so a daemon can wrap it in a transaction-backed store.

## Alternatives considered

Keeping balances in client saves cannot prevent tampering. Adding a second storage layer before the records transaction API exists would create an incompatible persistence contract.

## Consequences

A service can adopt the operation and error semantics now, then replace the in-memory state with the records-backed implementation from #1676 without changing callers.

## Verification

`go tool nsgo check ./pkg/online/economy`, `go tool nsgo test ./pkg/online/economy`, `bun run verify-notes`, and `go run ./tools/changelog check` pass.
