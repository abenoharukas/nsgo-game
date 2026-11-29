# Agent Note: Image import target overrides

Status: implemented
Archived: 2026-11-30

## Problem

Image sidecars could not express target-specific compression formats or maximum dimensions.

## Decision

Extend `importsettings.Image` with `MaxSize` and per-target `ImageOverride` values while preserving existing filter, format, mipmap and sRGB fields.

## Alternatives considered

- Separate sidecars per platform duplicate source metadata and drift.
- Encoding target overrides as arbitrary maps weakens schema tooling.

## Consequences

Asset builders can resolve one source image into platform-specific variants. Folder-default resolution and encoder integration remain follow-up work.
