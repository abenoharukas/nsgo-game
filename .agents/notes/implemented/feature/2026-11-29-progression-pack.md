# Agent Note: Level-pack progression format

Status: implemented

## Problem

Puzzle and arcade games need a small authored level-pack contract that keeps level IDs, star targets, and unlock thresholds stable across saves and tools.

## Decision

`pkg/progression` defines a version-one YAML pack with unique level IDs, one-to-three star targets, and explicit star thresholds. Parsing uses known fields and canonical encoding, while `Unlocked` applies the threshold without consulting a clock or global state.

## Alternatives considered

Keeping unlock rules in a template would duplicate validation across games. Using a generic map would permit misspelled fields and make canonical round trips unreliable.

## Consequences

Future level-select templates can build saves and UI on this format. Per-level scoring, pack metadata, and editor tooling remain follow-up work.
