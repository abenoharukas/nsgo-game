# Agent Note: Pause-aware haptic presets

Status: implemented

## Problem

Haptics exposed raw rumble steps and an optional motor sink, but callers repeated feedback patterns and had no explicit pause state. A pause menu could leave a pattern active until its duration ended, and each game had to choose motor strengths for common hit and explosion feedback.

## Decision

`pkg/input.Haptics` exposes named `RumblePreset` values for hit, heavy hit, explosion and an engine segment. `PlayPreset` routes each preset through the existing vibration scale and sink. `SetPaused` stops an active pattern immediately and makes `canEmit` reject new mobile or motor feedback until resumed. Lifecycle background handling remains separate so platform suspension and an in-game pause both stop feedback.

## Alternatives considered

### Leave patterns to each caller

This preserves the smallest API, but repeats strengths and durations across games and makes accessibility tuning inconsistent. Built-in presets centralize the common defaults while retaining `PlayPattern` for custom effects.

### Pause by only skipping `Update`

Skipping scheduler updates would leave the motor running for its originally requested duration and would not suppress direct haptic pulses. Pausing through `canEmit` and `StopRumble` silences both output paths immediately.

## Consequences

Games can trigger consistent tactile feedback with one preset call and connect pause-menu state without maintaining their own cancellation flag. Presets are intentionally small defaults, and games still own player routing and platform-specific rumble sinks. Existing custom patterns and vibration scaling remain compatible.
