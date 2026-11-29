# Agent Note: restore scene motion behavior schemas

Status: implemented

## Problem

The merge/2387 integration removed the motion behavior implementation and its tests from `pkg/sceneformat` and the corresponding helpers from `pkg/motion`, while `tools/gameschema` continued to reference the ten component constructors. Current builds therefore failed before tests could run.

## Decision

Restore the complete deterministic motion helper and scene behavior implementation from the last integrated commit, remove the temporary behavior stubs, and regenerate the published scene schemas from the restored component types. Keep the separate input behavior configuration format and register the restored motion components through the existing scene registry.

## Alternatives considered

- Delete the gameschema constructor references. This would hide the missing scene behavior API and publish incomplete schemas.
- Recreate only empty constructor stubs. That would make compilation pass while losing runtime stepping, validation, events, and the existing regression coverage.

## Consequences

The motion behavior API, runtime stepping, tests, and generated scene schema definitions are present again. The restoration also reinstates the larger `pkg/motion` helper surface that the scene behavior implementation depends on.
