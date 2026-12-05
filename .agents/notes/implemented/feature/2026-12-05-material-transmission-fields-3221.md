# Agent Note: Material transmission and IOR fields

Status: implemented

## Problem

Scene material files could not express the transmission and index-of-refraction inputs already supported by the renderer. Unknown fields were rejected, forcing glass materials to use opacity blending.

## Decision

`resource.Material` accepts optional `transmission` and `ior` scalar fields. Transmission is validated in [0, 1]. IOR uses zero as the omitted/default value and otherwise must be finite and at least 1. Shader materials reject both fields alongside the other built-in PBR controls, preserving the custom-shader contract.

## Alternatives considered

A pointer IOR would distinguish omission from zero but would add a new representation unlike the existing scalar PBR controls; zero-as-default matches the renderer's default behavior and keeps YAML concise.

## Consequences

Material files can now round-trip these values and validate malformed inputs with field-specific errors. This data contract is ready for the scenemodel shading and render-pass integration that follows; the fields do not change rendered output until that integration lands.
