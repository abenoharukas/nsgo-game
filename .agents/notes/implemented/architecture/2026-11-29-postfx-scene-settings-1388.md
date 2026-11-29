# Agent Note: Scene post-processing settings

Status: implemented

## Problem

The scene format could not describe post-processing choices, so glow, SSAO, anti-aliasing and depth of field had to be wired outside scene files.

## Decision

`EnvironmentDoc` now carries nested glow and SSAO settings plus an explicit anti-aliasing mode. `Camera3DDoc` carries practical depth-of-field values. Scene validation rejects negative controls and unknown AA modes before renderer setup.

## Alternatives considered

- Renderer-only options would make editor previews diverge from scene playback.
- A free-form effects map would weaken schema checks and make quality presets ambiguous.

## Consequences

Scene files can carry post-processing intent for future renderer integration. This slice defines and validates the format. PostStack construction and custom pass scheduling remain follow-up work.
