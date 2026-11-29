# Agent Note: Merge-game chain format

Status: implemented

## Problem

The merge-game template proposal needs versioned chain data with strict fields and deterministic round trips, but no package defines that contract yet.

## Decision

`pkg/mergegame` owns a version-one YAML document containing named chains and ordered tiers with integer values. Parsing refuses unknown fields, duplicate IDs, malformed tiers, unsupported versions, and trailing documents. Encoding validates the document and emits canonical YAML. Runtime callers can query the next tier without knowing the storage layout.

## Alternatives considered

Reusing `loot` would model weighted generator outputs but not ordered merge progression or tier values. Keeping the data inside a template would prevent other merge games from sharing validation and round-trip behavior.

## Consequences

The future `merge2d` template can build board and generator systems on a stable data package. Generators, energy, persistence, and UI remain follow-up work for the template slice.
