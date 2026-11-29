# Agent Note: restore input lifecycle watching

Status: implemented

## Problem

The merge/2387 integration retained callers of `Actions.WatchLifecycle` but dropped the method itself. Packages that register lifecycle watching no longer compiled, and held input could remain active when an app was backgrounded.

## Decision

`Actions.WatchLifecycle` registers a scope effect that calls `Reset` whenever the scope lifecycle is not active. The watcher remains tied to the scope, and a regression test covers inactive and background transitions while a key is held.

## Alternatives considered

- Reset only from individual key, touch, and controller watchers. This duplicates lifecycle handling and leaves future input sources easy to miss.
- Reset from the application loop without a scope effect. This does not follow the existing scope lifecycle ownership and is harder to stop with the scope.

## Consequences

Focus loss and backgrounding release keys, buttons, touches, controller state and pending latches through the existing `Reset` path. The watcher does no work after its scope ends. The additional regression test protects the method from being lost in a future integration merge.
