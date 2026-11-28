# Agent Note: Crash report durability and grouping

Status: implemented

## Problem

Recovered panic reports were delivered only to an in-memory callback, so a process exit could lose them. Reports had no stable grouping key for repeated failures.

## Decision

`CrashReporter` writes reports to an optional private JSON queue before invoking the in-memory reporter. `CrashUploader.Flush` gates delivery on consent, scrubs reports before upload, removes only successfully delivered files, and leaves failed files queued for retry. `CrashReport.Fingerprint` hashes normalized message and stack text after removing runtime addresses, goroutine IDs and source line numbers.

`CrashOptions.QueueDir` persists each recovered report through a private temporary file and atomic rename before invoking `Reporter`. `LoadQueuedReports` reads valid JSON queue entries in deterministic order. `CrashReport.Fingerprint` hashes a normalized message and stack after removing runtime addresses, goroutine IDs and source line numbers.

## Alternatives considered

Writing directly to the final filename could leave truncated JSON after a crash. Grouping by the raw stack would split reports when scheduling or line numbers change.

## Consequences

Games can retry queued reports on the next launch and group matching failures without adding a third-party SDK. Consent-gated upload and NSGo fatal crash-file collection remain caller responsibilities.

## Verification

`go tool nsgo test ./pkg/online/liveops -run Crash -count=1`, `go tool nsgo check ./pkg/online/liveops`, `bun run verify-notes`, and `go run ./tools/changelog check` pass.
