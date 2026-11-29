# Agent Note: Approval-scoped asset plans

Status: implemented

## Problem

Projects need a reviewable record of asset work that remains, including priority, placeholders and the approval that authorizes a batch of generator spending. No versioned file format represented that plan.

## Decision

`pkg/project` reads and writes an optional root `assets.plan.yaml` with version 1. A plan contains batches, each batch has one approval string, and each item has a unique ID, media kind, project-relative target, priority, optional placeholder and notes. The codec rejects unknown fields, duplicate YAML keys, anchors, trailing documents, duplicate IDs, absolute targets and unsupported enum values. It emits deterministic YAML with a published schema header.

The first slice records planning intent only. It does not invoke generators, reserve money or mutate asset files. Those operations can consume the stable plan IDs and approval boundaries later.

## Alternatives considered

- Put plan entries under `game.yaml`. That keeps one project file, but mixes runtime settings with mutable production work and makes approval batches difficult to review independently.
- Use unstructured JSON. YAML is the repository's author-facing format and already has strict loader, conformance and schema tooling.

## Consequences

Plans are human-editable, deterministic and schema-completable. Existing projects are unaffected because the file is optional. Future tooling must preserve batch approval boundaries and item IDs when adding generation or editor workflows.
