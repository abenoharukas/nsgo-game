# Agent Note: Haptics pause suppression

Status: implemented

## Problem

Pausing a game left active rumble patterns running and allowed new haptics from
pause-menu interactions.

## Decision

`input.Haptics.SetPaused` stops active rumble and makes `canEmit` reject all new
haptic output while paused. The caller controls pause transitions alongside its
loop.

## Alternatives considered

- Inferring pause from loop state was rejected because Haptics can be shared by
  multiple loops and does not own a loop.
- Silently delaying patterns was rejected because a paused game should not replay
  stale tactile events after resume.

## Consequences

Games can synchronize tactile feedback with pause menus using one explicit hook.
Per-player controller routing and platform rumble integration remain follow-up.
