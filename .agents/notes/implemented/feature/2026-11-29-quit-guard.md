# Agent Note: Unsaved-progress quit guard

Status: implemented

## Problem

Games with manual saves had no shared policy for window close, Cmd+Q, Alt+F4,
or forced shutdown. Each template could either lose progress silently or ask in
paths where the platform cannot wait.

## Decision

The root package exposes `QuitGuard` with `Unsaved`, `Save`, `Decide`, and
`SaveForced`. Ordinary unsaved requests return `QuitAsk`. Forced requests return
`QuitSaveAndAllow` and may perform a best-effort save that does not block quit.

## Alternatives considered

- Treating forced shutdown like an ordinary dialog was rejected because the
  platform may terminate the process before a response.
- Always saving on quit was rejected because some games intentionally discard a
  run and because save failures should not trap the player in a quit loop.

## Consequences

Desktop, mobile lifecycle, and template adapters can share deterministic policy
and test it without platform bindings. Wiring concrete dialogs and template
state remains follow-up work.
