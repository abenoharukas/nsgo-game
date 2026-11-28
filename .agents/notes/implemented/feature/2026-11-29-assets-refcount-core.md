# Agent Note: Shared asset reference cache

Status: implemented

## Problem

Groups that share a decoded asset need independent handles while keeping one value alive until every owner releases it.

## Decision

`assets.RefCache[T]` maps a URI key to one decoded value and reference count. Each `Ref` has shared release state, so copied handles cannot double-close. The cache closes the value only at the last release and closes duplicate concurrent loads immediately.

## Alternatives considered

Returning raw values leaves ownership ambiguous. A value-local `sync.Once` would be copied with the handle and allow duplicate release calls.

## Consequences

Manager and group loaders can adopt a tested ownership primitive without changing current loaders. YAML group declarations and manager integration remain follow-up work.

## Verification

`go tool nsgo check ./pkg/assets`, `go tool nsgo test ./pkg/assets -run RefCache`, `bun run verify-notes`, and `go run ./tools/changelog check` pass.
