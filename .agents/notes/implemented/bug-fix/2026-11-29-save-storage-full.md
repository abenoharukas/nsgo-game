# Agent Note: Save storage-full error boundary

Status: implemented

## Problem

Storage-backed saves exposed platform-specific full-disk errors, so games could not show one recovery message across backends.

## Decision

`save.ErrStorageFull` wraps `core.StorageFullError` at the store boundary while preserving the underlying error for callers that need details. Existing backup and corruption behavior remains unchanged.

## Alternatives considered

- Match operating-system error strings in each game. Those strings differ across platforms and backends, so the package exports one sentinel.

## Consequences

Games can detect storage exhaustion consistently with `errors.Is`, while backend-specific diagnostics remain available through the wrapped error.
