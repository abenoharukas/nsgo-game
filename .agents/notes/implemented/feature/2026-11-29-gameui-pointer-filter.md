# Agent Note: Game UI pointer filter contract

Status: implemented

## Problem

Game UI pointer hit behavior had no reusable contract for opaque panels that should stop world input, pass a hit to parents, or ignore the pointer.

## Decision

`PointerFilter` defines Stop, Pass and Ignore, and `ResolvePointerFilter` returns explicit hit and consumed flags. The helper is independent of widget drawing and can be used by Root hit testing.

## Alternatives considered

- **Treat every hit as consumed**: prevents HUD controls from composing with parent handlers.
- **Treat every decorative widget as transparent**: lets taps leak into the game world behind opaque HUD panels.

## Consequences

Games can share pointer propagation semantics before the full widget integration lands. Tooltips and drag/drop state remain follow-up work.

## Verification

`TestResolvePointerFilter` covers Stop, Pass and Ignore behavior. Game UI package checks pass.
