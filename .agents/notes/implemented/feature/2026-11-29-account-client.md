# Agent Note: Secure account session client

Status: implemented

## Problem

Games had to keep account sessions and refresh bearer tokens themselves, often putting the long-lived secret in plain storage or refreshing concurrently.

## Decision

`liveops.Account` stores the session through `core.Secrets`, refreshes under a mutex with an expiry margin, and clears secure state when the service rejects a session. `Token` can be passed directly to cloud, leaderboard or netplay clients.

## Alternatives considered

Keeping sessions in `core.Storage` exposes them to ordinary app data readers. Refreshing without serialization can rotate the same session concurrently and lose the newest token.

## Consequences

Games share one secure session and refresh path. Platform sign-in and conflict UI remain explicit caller workflows until the account credential APIs are integrated.

## Verification

`go tool nsgo check ./pkg/online/liveops`, `go tool nsgo test ./pkg/online/liveops`, `bun run verify-notes`, and `go run ./tools/changelog check` pass.
