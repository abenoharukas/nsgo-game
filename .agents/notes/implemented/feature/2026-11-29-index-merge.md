# Agent Note: Project index merge contract

Status: implemented

## Problem

Branches that add or edit files near one another in `game.index.yaml` produced line conflicts even when their entries were independent. The index had no reusable structural merge contract.

## Decision

`pkg/tooling/refs.MergeIndex` merges validated indexes by path with three-way semantics. One-sided changes and independent additions are retained. Concurrent edits to one path return a deterministic conflict record and keep ours in the best-effort result, allowing a later `game index` run to regenerate the authoritative hash or UID.

## Alternatives considered

Line-based Git merging cannot identify entries by path and reports false conflicts for neighboring additions. Automatically choosing one side for concurrent edits would silently discard a UID or hash, so those cases remain explicit conflicts.

## Consequences

Callers can build an `nsgo-index` merge driver on this contract without duplicating index parsing, ordering, or conflict policy. The helper validates all inputs and always returns sorted output.
