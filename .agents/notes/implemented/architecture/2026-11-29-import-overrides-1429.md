# Agent Note: image import overrides

Status: implemented

## Problem

Image sidecars could not select newer KTX2 formats or express target-specific compression and size limits.

## Decision

Expand the validated format vocabulary and add `maxSize` plus per-target `ImageOverride` fields. `Validate` keys `targets` by `project.Platforms`, checks each override's filter and format against the same lists as the image's, and keeps `maxSize` in [0, 16384]; map keys are checked in sorted order so the reported error is the same on every run. Two branches implemented this slice of #1429; the second note was archived and the two changelog lines merged. Folder defaults and the per-target build in `game assets` are not implemented, so the fields are recorded and checked only.

## Consequences

A single source sidecar can describe platform-specific compression intent while existing fields remain compatible.

## Alternatives considered

- Duplicate source images per platform, which increases storage and drift.
- Encode platform policy only in build scripts, which hides it from asset review.
