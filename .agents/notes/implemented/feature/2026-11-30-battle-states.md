# Agent Note: deterministic battle states

Status: implemented

## Problem

The battle runner had no deterministic representation for damage-over-time, action blocking, or expiring status effects.

## Decision

The existing battle runner now carries ordered `State` values on each `Fighter`. A hostile `Action` may add one after a successful hit. At the start of each turn, active states apply fixed damage, block commands when requested, decrement their duration, and emit expiry events. States are copied by `Runner.Snapshot` and `Restore`, preserving deterministic seeded replay.

The state vocabulary is intentionally small and presentation-independent. It does not add formulas, elements, item use, or enemy AI, which remain separate battle rules.

## Alternatives considered

Keeping status effects in presentation code would make replay and restore dependent on UI state. Embedding the small state vocabulary in the runner keeps simulation behavior deterministic.

## Consequences

Replays and restored battles retain status effects. More advanced effects still require separate rules and data contracts.
