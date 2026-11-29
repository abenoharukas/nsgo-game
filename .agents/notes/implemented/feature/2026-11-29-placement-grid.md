# Agent Note: Placement grid core

Status: implemented

## Problem

Building games repeatedly implement footprint bounds, occupancy checks, and rotated masks, which causes inconsistent placement behavior.

## Decision

`pkg/placement` provides a generic square grid, footprint masks, clockwise quarter-turn rotation, deterministic validation failures, placement, removal, and cell lookup.

## Alternatives considered

Keeping one-cell checks in each template cannot express rotated multi-cell buildings. Coupling the core directly to tilemap or world3d would prevent use by custom and board grids.

## Consequences

Templates can add tags, previews, undo, and persistence around a shared occupancy core. Isometric, hexagonal, and typed tile tags remain follow-up work.
