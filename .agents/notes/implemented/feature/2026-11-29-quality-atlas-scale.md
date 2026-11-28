# Agent Note: Quality atlas scale preference

Status: implemented

## Problem

Quality presets reduced rendering and particle costs but did not expose a matching sprite-atlas scale for runtime asset loaders.

## Decision

`quality.Preset` carries optional `atlas_scale`, and `Atlas()` returns a validated scale with full-resolution fallback. Built-in Low selects 0.5, while Medium and High select 1.

## Alternatives considered

- **Reuse `resolution_scale` directly**: couples atlas memory policy to render-buffer policy, which games may tune independently.
- **Require every custom preset to add the field**: breaks existing YAML and programmatic presets, so omission falls back to 1.

## Consequences

Asset loaders can choose reduced atlas variants consistently with quality tiers without changing existing presets. Variant generation and loader name resolution remain integration work.

## Verification

Quality package tests and checks cover built-in atlas preferences and existing preset compatibility.
