# Agent Note: Mainland China compliance policy checks

Status: implemented

## Problem

Games needed to repeat statutory minor play windows and spending limits while keeping identity verification and authoritative time on their own service.

## Decision

`pkg/online/compliance` provides pure policy checks for verified age, Beijing-time play windows and per-payment/monthly CNY limits. It accepts a holiday calendar supplied by the server and refuses unknown ages and invalid amounts.

## Alternatives considered

Embedding provider-specific real-name SDKs would tie the game module to channel contracts. Trusting client wall clocks would allow minors to bypass windows, so the package accepts a server-provided time and holiday calendar.

## Consequences

Publisher integrations can share deterministic policy checks while retaining control of NPPA verification and server login/logout reporting.

## Verification

`go tool nsgo check ./pkg/online/compliance`, `go tool nsgo test ./pkg/online/compliance`, `bun run verify-notes`, and `go run ./tools/changelog check` pass.
