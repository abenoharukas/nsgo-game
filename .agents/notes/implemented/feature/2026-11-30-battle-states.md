# Agent note: deterministic battle states

Status: implemented

The existing battle runner now carries ordered `State` values on each `Fighter`. A hostile `Action` may add one after a successful hit. At the start of each turn, active states apply fixed damage, block commands when requested, decrement their duration, and emit expiry events. States are copied by `Runner.Snapshot` and `Restore`, preserving deterministic seeded replay.

The state vocabulary is intentionally small and presentation-independent. It does not add formulas, elements, item use, or enemy AI, which remain separate battle rules.
