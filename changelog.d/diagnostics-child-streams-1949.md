### Added

- Editor: every child process the editor starts — external agent runs, asset builds, device builds and device runs, exports, release builds and store uploads, code review's `go tool nsgo check` and `go tool nsgo test` runs, and headless playtests — now writes its output into a diagnostics stream (`agent`, `asset-build`, `device-build`, `export`, `release-build`, `code-review`, `playtest`), redacted the same way as the rest of the diagnostics logs, so Export Diagnostics carries what a build or an agent printed.
- Editor: `diaglog.Redactor.RedactSecrets` replaces only the exact secrets, and the editor's UI-side secret masking (`redactSecret`, `redactSecrets`) now goes through it, sharing one secret list with the diagnostics logs.
