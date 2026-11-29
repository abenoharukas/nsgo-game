# Agent Note: Animation modifier stack

Status: implemented

## Problem

IK and other pose corrections had no shared post-animation ordering or influence contract, so every game rebuilt pose plumbing.

## Decision

Add `anim3d.ModifierStack` with ordered `Modifier` callbacks and clamped per-modifier influences. The stack clones the input pose and applies enabled corrections in declaration order.

## Alternatives considered

- Applying modifiers through unordered maps would make animation results nondeterministic.
- Hard-coding IK into the player would prevent look-at, limits and custom modifiers from composing.

## Consequences

Future look-at, CCD, limits and foot-placement implementations share one deterministic entry point. Solvers, bone-name rig resolution and allocation-free pose reuse remain follow-up work.
