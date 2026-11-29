# Agent Note: Template manifest mismatch coverage

Status: implemented

## Problem

The versioned `template.yaml` parser and every downstream reader already rejected unknown fields and invalid vocabularies, and the CLI checked that a manifest ID matched its registry name. The malformed-manifest list test covered a schema error and a missing file, but not that registry mismatch, leaving the cross-reader failure mode unprotected.

## Decision

Add a malformed embedded test manifest whose valid schema has the wrong `id`. `game new -list` and `-list -json` must omit it, report the mismatch alongside other manifest errors, and continue listing valid templates. Keep the existing parser, editor and MCP readers unchanged because they already consume the validated manifest attached to the editor registry.

## Alternatives considered

Changing the parser to know the registry name would couple a reusable format package to CLI concerns. Adding a second manifest loader would allow the editor and MCP to diverge. The registry-level check is the correct boundary for identity.

## Consequences

A template directory copied with a stale or renamed manifest ID is visible as a precise list error and cannot silently create an incorrectly named project. Valid templates remain available in the same command invocation.

## Verification

`go tool nsgo test ./internal/gamecli -- -run TestTemplateListReportsABrokenManifest -count=1` and `go tool nsgo check ./internal/gamecli` pass.
