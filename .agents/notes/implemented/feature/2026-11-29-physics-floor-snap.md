# Agent Note: Physics floor snap

Status: implemented

## Problem

This historical implementation note was missing the standard decision-record sections.

## Decision

`World.MoveAndSlideWith` now accepts a bounded floor snap distance and reports resolved velocity and last motion. The zero value preserves existing behavior. The snap is applied only in grounded mode after a step without a floor contact.

## Alternatives considered

None were recorded for this historical note.

## Consequences

The implementation record now follows the repository's required format while preserving its original substance.
