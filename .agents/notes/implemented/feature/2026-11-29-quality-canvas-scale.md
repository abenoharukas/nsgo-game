# Agent Note: Quality canvas scale accessor

Status: implemented

## Problem

Quality presets already carried `ResolutionScale`, but games had no selector-level accessor to apply the current value when the NSGo canvas API becomes available.

## Decision

`Selector.CanvasScale` returns the current preset's resolution scale alongside `Preset` and `Level`. It does not import or call a newer NSGo canvas field, preserving compatibility with the repository's pinned NSGo release.

## Alternatives considered

- **Bump the NSGo dependency immediately**: rejected because the pinned release does not expose `Canvas.ResolutionScale` yet.
- **Read `Preset()` at every caller**: works but duplicates the intent and makes future canvas integration inconsistent.

## Consequences

Callers can wire the scale in one place after upgrading NSGo. The current game layer cannot change canvas rasterization until that dependency is released.

## Verification

`TestSelectorCanvasScaleFollowsPreset` covers the accessor and quality package checks pass.
