# Agent Note: Terrain scene object field

Status: implemented

## Problem

Terrain files could be authored and used for heightfield colliders, but a scene object had no validated field for naming terrain geometry.

## Decision

`sceneformat.ObjectDoc.Terrain` accepts relative `.terrain.yaml` or `.terrain.yml` paths and rejects combining terrain with mesh, model, or grid map geometry. The matching override field is available for scene instances.

## Alternatives considered

Treating terrain as a generic model would lose the terrain loader's heightmap and material semantics. Accepting arbitrary extensions would defer typo detection until rendering.

## Consequences

Scene files can now carry a stable terrain reference for future `scenemodel` and editor renderers. Loading and drawing terrain chunks remain follow-up work.
