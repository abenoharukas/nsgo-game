# Agent Note: model import clip metadata

Status: implemented

## Problem

Model animation loops, clip slices and material substitutions were scattered across code instead of reviewable sidecar metadata.

## Decision

Add typed `ModelClip`/`ModelSlice`, FPS, material map and skipped-node fields to `importsettings.Model`. `Validate` lists each source animation once, gives every produced clip a unique non-empty name, refuses `name` or `loop` on a clip that has slices (each slice sets its own), and requires slices with `end` after `start` (both frames included) in ascending order without overlap; material paths stay inside the project and skipped nodes are listed once. Nothing reads the fields yet: `game assets` does not slice or skip, and `scenemodel` does not remap materials.

## Consequences

Import tooling and editors have a stable contract for per-clip and per-material settings without changing existing model defaults.

## Alternatives considered

- Keep settings in Go call sites, which hides them from asset review.
- Re-export every model variant, which duplicates source assets.
