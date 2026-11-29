# Agent Note: Deterministic spawn director core

Status: implemented

## Problem

Each shooter template owns a different wave format and spawn loop. Designers cannot reuse schedules, and spawns outside the camera or live-enemy caps are implemented inconsistently.

## Decision

`pkg/spawn` defines a strict versioned YAML `Document` of timed waves and groups. `Director.Step` advances elapsed time, emits deterministic `Spawn` values through a supplied `random.Stream`, enforces `maxLive`, and leaves entity creation to the game. `RingPosition` places events outside a view rectangle, and `State` captures elapsed time, group progress, live count and random state for saves and replays.

## Alternatives considered

### Move one template's wave type into the package

That would preserve only one game's fields and force other genres to adapt around it. A small generic schedule keeps the director independent of entity or rendering packages.

### Let the director create entities

Entity ownership differs across scene, ECS and plain-struct games. Emitting plain events preserves that boundary and keeps scheduling deterministic.

## Consequences

Shooters and survivors-like games can share deterministic scheduling and cap logic. Curves, spawn shape catalogs, rewards and migration of existing templates remain follow-up integrations for the broader issue.
