# Agent Note: Hand-placed foliage instances

Status: implemented

## Problem

Procedural foliage density and seeds cannot preserve a landmark tree when a designer changes the scatter settings.

## Decision

Add versioned `instances` records with XZ position, yaw and scale to foliage layers. `FoliageLayer.ExplicitInstances` resolves them against the terrain height and keeps them independent of procedural scattering.

## Alternatives considered

- Encode landmarks only in the density map. A density map cannot preserve an individual transform or yaw, so explicit records are needed.
- Mix placements into the seeded candidate stream. That would let quality subsampling hide landmarks and make their order depend on the seed.

## Consequences

Terrain authors can keep named landmark placements stable while tuning procedural density. The editor can later add a placement brush without changing the runtime representation.
