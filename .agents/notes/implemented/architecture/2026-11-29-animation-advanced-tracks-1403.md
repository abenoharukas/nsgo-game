# Agent Note: Advanced animation tracks

Status: implemented

## Problem

Animation events carried only a name, and clips could not schedule sound resources or nested animation playback.

## Decision

`resource.Animation` now accepts timed `SoundKey` and `ClipKey` records. Events may carry scalar-compatible argument maps while preserving existing event names and timing.

## Alternatives considered

- Encoding sounds and nested clips as arbitrary event-name conventions would prevent editor tooling from identifying track types.
- A separate animation schema version would force existing clips through a migration despite all fields being optional.

## Consequences

Animation editors and players can inspect richer timeline intent. Runtime sound scheduling, nested player cycle checks and reverse playback remain follow-up work.
