# Agent Note: Stats effect metadata

Status: implemented

## Problem

Stats effects had lifetime and modifiers but no validated vocabulary for instant, timed, or infinite application and no metadata for periodic or immunity-aware gameplay hooks.

## Decision

Add optional `kind`, `period`, `grantTags`, and `immuneTo` fields to the existing effect format. Validation accepts the new vocabulary while preserving version 1 files and legacy `steps` semantics.

## Alternatives considered

- A separate effect format would duplicate stat and modifier validation and break existing files.
- Embedding target-specific immunity logic in `stats.Sheet` would couple the generic stats package to gameplay tags.

## Consequences

Ability/effect systems can consume a strict deterministic descriptor for periodic and immunity rules. The bounded change leaves application policy and event delivery to gameplay code.

## Verification

Focused tests cover valid timed period metadata and reject unknown effect kinds.
