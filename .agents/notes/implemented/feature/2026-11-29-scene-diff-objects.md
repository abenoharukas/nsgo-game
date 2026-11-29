# Agent Note: Deterministic scene object diffs

Status: implemented

## Problem

Scene review had no exported structural comparison API. The editor's internal
logic could identify object-level edits, but tools and future CLI review could
not reuse it.

## Decision

`sceneformat.DiffObjects` flattens nested objects by stable ID and reports added,
removed, and changed entries with before/after documents. Output is deterministic
by sorted object ID and does not mutate either scene.

## Alternatives considered

- Comparing YAML text was rejected because ordering and formatting obscure moves
  and field changes.
- Reusing editor-private helpers was rejected because CLI and tooling cannot
  depend on editor internals.

## Consequences

Editors and future `game diff` commands have a small reusable structural core.
Layer moves, UID rename tracking, data-table diffs, and CLI formatting remain
follow-up work.
