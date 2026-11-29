# Agent Note: Exclude debug monitor tests from release builds

Status: implemented

## Problem

The monitor implementation is replaced by a no-op under the `release` build tag, but `monitors_test.go` had no matching build constraint. Release CI therefore ran debug monitor assertions against the intentional empty implementation.

## Decision

Mark the monitor behavior tests with `//go:build !release`. Release behavior remains covered by the existing release-tag tests, while the ring-buffer tests continue to exercise the debug implementation.

## Alternatives considered

Teaching the release stub to retain monitor history would defeat the zero-cost release contract. Changing the assertions to accept both implementations would stop testing the debug monitor behavior.

## Consequences

Release-tag tests no longer fail because they exercise the wrong implementation. The debug monitor tests remain unchanged and continue to verify chronological samples, replacement, reset, and overlay integration.

## Verification

`go tool nsgo test ./pkg/tooling/gamedebug -tags release` and `go tool nsgo test ./pkg/tooling/gamedebug` pass.
