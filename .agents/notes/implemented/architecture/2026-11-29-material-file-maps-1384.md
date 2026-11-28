# Agent Note: Material file maps and render modes

Status: implemented

## Problem

Material YAML files exposed only a base color texture and a few scalar values, so normal, ORM, emissive maps and common alpha/depth/culling controls could not be represented in the text resource format.

## Decision

Extend `resource.Material` with strict, optional map and mode fields. `TextureMap` carries a project-relative texture path with an optional scale or strength. `AlphaSettings`, `DepthSettings`, and `UVSettings` keep nested values grouped as they appear in authoring tools. Validation rejects unknown enum values, invalid paths, negative map controls and out-of-range alpha/toon controls. The schema remains version 1 because the additions are optional and do not change existing field meanings.

## Alternatives considered

- A free-form map keyed by shader binding names would make authoring concise but would bypass strict unknown-field checks and deterministic validation.
- Bumping the resource schema version would force every existing material through a migration even though all new fields are optional and legacy values retain their meaning.

## Consequences

Material files can now describe the data needed by future scenemodel and renderer mapping work. This slice validates and round-trips the format. Loading the map images into `scenemodel.Material` and selecting pipeline variants remains follow-up work.
