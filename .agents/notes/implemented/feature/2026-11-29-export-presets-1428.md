# Agent Note: Export preset feature metadata

Status: implemented

## Problem

Export presets were keyed only by platform and could not describe named variants, feature tags, build tags or asset filters.

## Decision

Extend `project.Preset` with optional name, features, tags, include and exclude fields while preserving platform, targets and delivery behavior.

## Alternatives considered

- Maintaining separate game.yaml copies causes variants to drift and cannot share review history.
- Overloading platform names would prevent multiple variants for one platform.

## Consequences

Release tooling can consume named variant metadata from one project file. Override merging, generated feature constants and editor export UI remain follow-up work.
