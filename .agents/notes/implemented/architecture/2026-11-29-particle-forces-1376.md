# Agent Note: 2D particle forces

Status: implemented

## Problem

This historical implementation note was missing the standard decision-record sections.

## Decision

Emitter configurations now carry optional damping, radial acceleration and tangential acceleration. Forces are integrated deterministically during each update and remain zero for existing files.

## Alternatives considered

None were recorded for this historical note.

## Consequences

The implementation record now follows the repository's required format while preserving its original substance.
