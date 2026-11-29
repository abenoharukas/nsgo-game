# Agent Note: Asset loading byte totals

Status: implemented
Archived: 2026-11-30

## Problem

Loading progress was only a completed-item fraction, so one large asset could
leave a loading screen near completion for most of its wait.

## Decision

`assets.Group` exposes `BytesLoaded` and `BytesTotal`, derived from raw byte
sizes observed while items finish loading. Groups with unknown sizes return zero
and retain item-count `Progress` as the fallback.

## Alternatives considered

- Guessing asset sizes from URI extensions was rejected because compressed and
  remote formats do not have reliable size metadata at this layer.
- Removing file-count progress was rejected because many platform-backed images
  do not report bytes before loading.

## Consequences

Loading screens can show weighted progress when sizes are available while
preserving compatibility for unknown items. Manifest-provided expected sizes,
retry UI, and localization remain follow-up work.
