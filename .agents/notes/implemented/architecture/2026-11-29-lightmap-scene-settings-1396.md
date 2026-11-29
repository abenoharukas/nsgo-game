# Agent Note: Scene lightmap settings

Status: implemented

## Problem

Scenes had no way to mark static geometry for baked lightmaps or classify lights as static, dynamic or disabled during baking.

## Decision

`ObjectDoc.Lightmap` carries static participation and texel scale. `LightDoc.Bake` carries the explicit bake mode enum. These fields remain independent of atlas sidecar details so scene parsing stays stable while baker formats evolve.

## Alternatives considered

- Inferring static participation from object names would be ambiguous and unsuitable for editor tooling.
- Encoding bake modes as booleans would not distinguish dynamic lights from disabled lights.

## Consequences

A future lightmap baker and scenemodel renderer can consume explicit scene intent. UV2 unwrap, atlas baking, sidecar generation and runtime binding remain follow-up work.
