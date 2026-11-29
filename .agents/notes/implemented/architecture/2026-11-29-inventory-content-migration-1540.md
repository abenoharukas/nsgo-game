# Agent Note: Inventory content ID migration during restore

Status: implemented

## Problem

An inventory save becomes unloadable when a release renames or retires an item ID. Games previously had to rewrite each save schema manually before calling strict `Container.Restore`.

## Decision

`Container.RestoreMigrated` accepts explicit rename and retirement maps, applies chained renames, drops retired entries, restores the resulting snapshot through the existing validation path, and returns a `RestoreReport` describing changes. `Restore` remains strict and unchanged for callers without migration policy.

## Alternatives considered

### Change `Restore` to silently accept unknown IDs

Silently dropping unknown content would hide mistakes and make corrupted saves look valid. Explicit maps keep migration policy reviewable and preserve strict behavior by default.

### Put migration logic in `save.Migration`

A save migration function cannot know the inventory catalog's current IDs or stack rules without duplicating inventory validation. Keeping the map at restore time lets the existing catalog checks remain authoritative.

## Consequences

Games can migrate inventory IDs without bumping a save schema for every content rename and can present a report to the player. The core slice leaves quest migration, YAML catalog declarations, and stack splitting for follow-up work, so callers currently supply maps from their own content release metadata.
