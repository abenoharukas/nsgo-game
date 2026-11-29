# Agent Note: routing the editor's child processes into diagnostics streams

Status: implemented

## Problem

PR #2044 gave the editor bounded, redacted diagnostics logs (`pkg/editor/diaglog`) but left two things open: the child processes the editor starts (external agent runners, asset and device builds, exports, release publishing, code review's check and test runs, headless playtests) printed nothing into the streams, so Export Diagnostics could not answer "what did the build actually say"; and the editor masked secrets in its UI through two local functions (`redactSecret` for the built-in agent, `redactSecrets` for store uploads) whose rule could drift from the shared `diaglog.Redactor`.

## Decision

The editor grows one writer per stream, created on demand by `Editor.childLogWriter` (`pkg/editor/diagnostics_child.go`) and kept on the editor (`childLogs`), closed by `Close`. Seven streams: `agent`, `asset-build`, `device-build`, `export`, `release-build`, `code-review`, `playtest`. Writers share a stream across runs because two independent writers on one file would race on rotation. A stream that cannot be created writes nowhere (`io.Discard`) — a diagnostics failure must never fail a build.

Wiring takes two shapes, chosen per site. Where output already flows through the editor's line-by-line panel writers, `childOutputStreamWriter` wraps the per-line callback: each line goes to the stream first, then to the panel, so the panel and the log see the same line. Where a runner receives plain `io.Writer`s, `childTee` appends the stream with `io.MultiWriter` at the byte level, which works for both call sites of `ExportCommandRunner` (the export panel and the release build) and for the code review check buffer. The two shapes exist because the panel path needs whole lines while a byte tee must not change what the panel parses. Store uploads have no writer at all — the progress callback carries the lines — so `loggingReleaseUploader` wraps the default uploader and writes each progress message as it is reported.

Secret masking shares one implementation: `diaglog.Redactor.RedactSecrets` replaces only the exact secrets. The URL, header and key-prefix patterns of `Redactor` deliberately do not run on UI paths, because the publish progress parser extracts printed store URLs from the same lines (`extractPublishURL`), and `Redactor` would cut a URL to its host, breaking the itch.io page link the editor opens after an upload. `redactSecret` and `redactSecrets` became thin delegations, and the placeholders the tests asserted changed from `[REDACTED]` / `[redacted]` to `<redacted>`, matching what the diagnostics zip already shows.

## Alternatives considered

- Byte-level tee everywhere: the panel writers would see partial lines at buffer boundaries and double-parse them; the line shape keeps the panel exact.
- A `log io.Writer` field on `AgentRequest` and `CodeReviewCheckRequest`: both are exported contracts shared with `editormcp`; threading the writer through the two runner functions and the default uploader keeps the contracts closed.
- Dropping the old functions and calling `diaglog.Redactor.Redact` at every UI site: masks URLs the UI legitimately parses and changes more user-visible text than the issue asks for.

## Consequences

A diagnostics zip now shows what every child process printed, which is the difference between guessing and reading when a build or an agent fails on another machine. The stream names are constants on `Editor` (`ChildLogAgent` and siblings); renaming them changes file names inside the zip, which is a format-visible change. `diaglog.Redactor.RedactSecrets` is exported API of an experimental package. The masking placeholder is now `<redacted>` everywhere in the editor.
