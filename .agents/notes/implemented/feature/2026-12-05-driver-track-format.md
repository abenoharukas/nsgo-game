# Agent Note: Driver track format

Status: implemented

## Problem

Cutscene files need a stable schema for expression-driven numeric channels before runtime systems consume them.

## Decision

The `driver` track is a built-in timeline kind with required `target`, `property`, and `expr` fields, optional variable aliases, and normal timed clips. Parsing validates expressions and rejects unsupported markers while preserving deterministic YAML round trips.

## Alternatives considered

None.

## Consequences

Authors can validate and review driver tracks independently of gameplay code; runtime evaluation is implemented by the companion driver runtime note.
