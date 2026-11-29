# Agent Note: Tiled navmesh obstacle query

Status: implemented

## Problem

Dynamic obstacle updates already rebuilt only their affected tiles, but corridor and crowd systems had no public way to retrieve that deterministic footprint for targeted validation.

## Decision

Expose `TiledNavMesh.ObstacleTiles`, returning a copy of the obstacle entry's sorted tile coordinates.

## Alternatives considered

- Recomputing the footprint in each caller could disagree with obstacle clipping and tile-boundary rules.
- Returning the internal slice would let queue consumers mutate mesh bookkeeping.

## Consequences

Consumers can schedule corridor checks and rebakes only for tiles touched by an obstacle while preserving encapsulation and deterministic ordering.

## Verification

Focused test covers footprint coordinates and proves the returned copy is isolated.
