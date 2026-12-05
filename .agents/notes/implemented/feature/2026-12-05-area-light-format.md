# Agent Note: Area light scene format foundation

Status: implemented

## Problem

Scene files accepted only directional, point and spot lights, so authors could not record a rectangular softbox in the versioned YAML format, and the renderer had no light kind to carry one (#3230).

## Decision

Version 4 scene lights accept `kind: area` with a finite positive `size: [width, height]`, stored as `*[2]float32` with `omitempty,flow` like `OccluderDoc.Size`. A plain `[2]float32` was tried first and rejected: go.yaml.in/yaml/v3 never treats an array as empty, so every saved light gained `size: [0, 0]` and existing scenes stopped round-tripping unchanged. Size on another kind, a missing or non-positive size, `shadows: true` and `bake: static` on an area light are field errors. The schema enum, three-way merge and the editor's kind switch carry `size` too.

Until rectangle shading lands, every runtime path lights an area light from its center as a point light: `SceneLights` emits a `render3d.ClusterLightArea` that the clustered shader attenuates like a point light (no cone term), and `LightRig`, `LightRigNear` and `DynamicLightRig` give it a point-light slot, so lightmapped static parts are lit by it too. Both paths keep `lightMask`. The asset checker counts area lights toward the local light cap.

## Alternatives considered

Skipping area lights in the paths that have no rectangle shading was rejected: a valid scene light would then light some surfaces (clustered) and not others (the rig behind lightmapped parts), which is harder to notice than a uniform approximation. Refusing area lights at build time until form-factor shading exists was rejected because it would leave the format change unusable. Accepting shadows and baking was rejected because those fields would appear to work while being ignored.

## Consequences

Area lights parse, validate, save, merge and render, but render as their center point: the rectangle's extent does not yet change the result. Still missing: the rectangle form factor (for example LTC) in the clustered and rig shaders, area shadows, static baking, and an `area` option with size fields in the editor's light inspector.
