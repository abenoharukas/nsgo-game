# Agent Note: image import overrides

Status: implemented

## Problem

Image sidecars could not select newer KTX2 formats or express target-specific compression and size limits.

## Decision

Expand the validated format vocabulary and add `maxSize` plus per-target `ImageOverride` fields.

## Consequences

A single source sidecar can describe platform-specific compression intent while existing fields remain compatible.

## Alternatives considered

- Duplicate source images per platform, which increases storage and drift.
- Encode platform policy only in build scripts, which hides it from asset review.
