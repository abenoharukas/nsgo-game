# Agent Note: Scene vignette screen effects

Status: implemented

## Problem

Scene-authored renders had no way to apply the existing CPU postfx reference effects after tone mapping. Callers had to add handwritten post-processing after `RenderImage`.

## Decision

`EnvironmentDoc.ScreenEffects` stores an ordered, validated list of named effects. The first supported effect is `vignette` with lower-camel-case numeric and CSS color uniforms. `scenemodel.buildEnvironment` compiles the effect chain, and `Built.ApplyScreenEffects` runs its CPU reference after readback. `RenderImage` invokes that helper so headless renders and direct renderer callers share the same path.

## Alternatives considered

Keeping effects in caller code preserves the scene schema but cannot make editor and headless scene renders reproducible. A GPU-only path would run in the viewport but cannot support the CPU reference renderer used by deterministic tests, so the chain uses the existing `postfx.Reference` implementation.

## Consequences

Scene files can author a vignette without Go glue and retain deterministic YAML round trips. Only effects with a CPU reference are eligible for this path, and additional effect names require explicit resolver entries and validation.
