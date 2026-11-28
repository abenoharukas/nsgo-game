# Agent Note: Incremental navbake3d geometry index

Status: implemented

## Problem

Rebuilding one navigation tile scanned every triangle in the level, so unrelated geometry made runtime tile rebakes slower as worlds grew.

## Decision

`navbake3d.Geometry` records triangle bounds in a deterministic XZ uniform grid, keeps wide triangles in a bounded fallback list, and returns sorted unique candidate indices for each tile query. `BakeTile` uses these candidates while preserving full-scan output.

## Alternatives considered

A full-level scan is simple but scales with unrelated geometry. A nondeterministic spatial structure would make candidate ordering and bake output harder to reproduce across runs.

## Consequences

Incremental tile baking now scales with nearby geometry and remains output-equivalent to the prior full scan. Named source removal/replacement, dirty-tile rebaker queues, and benchmark gates remain follow-up work.
