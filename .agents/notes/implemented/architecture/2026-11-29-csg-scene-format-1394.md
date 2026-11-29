# Agent Note: CSG scene format

Status: implemented

## Problem

Scenes could not author constructive-solid-geometry blockouts or declare whether generated geometry should receive collision data.

## Decision

`ObjectDoc.CSG` carries operation, primitive shape, dimensions and collision intent as strict text fields. The representation is independent of the eventual boolean algorithm and remains deterministic for scene tooling.

## Alternatives considered

- Encoding CSG as arbitrary component maps would lose stable schema names and editor discoverability.
- Baking immediately into binary meshes would violate text-authored scene expectations and prevent live blockout edits.

## Consequences

Future CSG mesh and collider bakers can consume scene records without format changes. Boolean geometry, extrusion and bake commands remain follow-up work.
