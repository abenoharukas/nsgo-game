# Agent Note: Scene physics collider shapes

Status: implemented

## Problem

This historical implementation note was missing the standard decision-record sections.

## Decision

Scene collider2d and trigger2d definitions can describe capsule and segment shapes. The scene builder scales endpoints with the owning object's transform and creates the corresponding runtime physics shape. Existing box and circle definitions remain unchanged.

## Alternatives considered

None were recorded for this historical note.

## Consequences

The implementation record now follows the repository's required format while preserving its original substance.
