# Agent Note: Runtime driver tracks in cutscenes

Status: implemented

## Problem

Cutscene driver tracks had a validated YAML format but no runtime behavior, so authored numeric expressions could not influence game systems during playback.

## Decision

`TimelinePlayer` evaluates active driver clips on every pose application, including seeks, using the existing expression evaluator. Variables resolve to supported numeric channels on the target scene document (`x`, `y`, `rotation`, `rotZ`, and `alpha`). The player reports the value and clip blend weight through `TimelineTarget.OnDriver`; malformed or unresolved expressions are skipped without interrupting playback. Driver remains a built-in track kind and keeps its declarative format.

## Alternatives considered

- Add direct mutation of scene objects for each property: rejected because driver properties are game-defined channels and cannot be mapped safely to arbitrary runtime state.
- Evaluate only from the fixed update loop: rejected because `Seek` and pose restoration must produce the same deterministic callbacks.

## Consequences

Games must apply `OnDriver` values to their own systems, while cutscene playback remains decoupled from gameplay components. Expressions are deterministic and can be sampled during scrubbing, but unsupported variable paths or expression errors produce no callback.
