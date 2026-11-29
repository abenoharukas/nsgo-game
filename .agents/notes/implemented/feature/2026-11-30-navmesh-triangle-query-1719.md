# Agent Note: Navmesh tile candidate query

Status: implemented

## Problem

The navmesh tile baker already maintained a spatial triangle index, but rebake schedulers could not access the deterministic candidate query without duplicating internal scans.

## Decision

Expose `Geometry.TriangleIndicesInBounds` as a stable copy of the sorted indexed candidates used by `BakeTile`.

## Alternatives considered

- Duplicating grid traversal in each rebake caller would risk divergent border and large-triangle behavior.
- Exposing mutable internal index state would allow callers to corrupt future bakes.

## Consequences

Schedulers can inspect and queue affected tiles through the same indexed path while preserving deterministic results and encapsulation.

## Verification

Focused test checks sorted candidates and proves mutating the returned slice does not affect later queries.
