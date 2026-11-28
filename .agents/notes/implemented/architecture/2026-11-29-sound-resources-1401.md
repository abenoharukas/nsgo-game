# Agent Note: Sound resource format

Status: implemented

## Problem

Sound variants, bus routing, voice limits and 3D attenuation were code-only, preventing sound designers from tuning them as text resources.

## Decision

Add a versioned `sound` resource with deterministic mode, weighted source variants, pitch/volume ranges, bus and optional spatial attenuation/cone fields. Source paths and ranges are validated during parsing.

## Alternatives considered

- Keeping cue construction in Go would require rebuilds for every mix adjustment.
- A generic untyped map would weaken source/path and range diagnostics.

## Consequences

Editors and scene/audio systems can reference one stable sound resource. Runtime cue loading and audio playback integration remain follow-up work.
