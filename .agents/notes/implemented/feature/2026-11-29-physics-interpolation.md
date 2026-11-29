# Agent Note: Fixed-step physics interpolation

Status: implemented

## Problem

This historical implementation note was missing the standard decision-record sections.

## Decision

Rigid bodies and tilemap cameras retain their previous fixed-step pose and expose deterministic interpolation and reset methods. Rendering callers can interpolate without mutating simulation state.

## Alternatives considered

None were recorded for this historical note.

## Consequences

The implementation record now follows the repository's required format while preserving its original substance.
