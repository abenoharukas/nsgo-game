# Agent Note: Template agent guidance consistency

Status: implemented

## Problem

The initial template guidance check only verified that each guide existed and was non-empty. Copies could drift from the canonical starter guide while the generated templates and internal CLI templates remained inconsistent.

## Decision

Use `template/template/AGENTS.md` and its `CLAUDE.md` import as canonical content. Check every public and internal template copy byte-for-byte against those files. Link the guidance and MCP setup from both language versions of the templates guide and replace the manual MCP registration example in the agent skill with `go tool game mcp install`.

## Alternatives considered

Keeping existence-only checks would allow copy drift. Generating files during every test would hide checked-in differences and make source review harder.

## Consequences

A changed canonical guide now requires updating all template copies, and newcomers see the same MCP setup command from the templates and agent-skill pages.

## Verification

`go tool nsgo test ./internal/repocheck -run TemplatesCarryAgentGuides -count=1`, `go tool nsgo check ./internal/repocheck`, `bun run verify-notes`, and `go run ./tools/changelog check` pass.
