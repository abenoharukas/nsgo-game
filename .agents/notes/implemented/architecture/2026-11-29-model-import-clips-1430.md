# Agent Note: model import clip metadata

Status: implemented

## Problem

Model animation loops, clip slices and material substitutions were scattered across code instead of reviewable sidecar metadata.

## Decision

Add typed `ModelClip`/`ModelSlice`, FPS, material map and skipped-node fields to `importsettings.Model`.

## Consequences

Import tooling and editors have a stable contract for per-clip and per-material settings without changing existing model defaults.

## Alternatives considered

- Keep settings in Go call sites, which hides them from asset review.
- Re-export every model variant, which duplicates source assets.
