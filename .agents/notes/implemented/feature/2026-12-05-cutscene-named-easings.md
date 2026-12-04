# Agent Note: Named resource interpolation curves in cutscene clips

Status: implemented

## Problem

Timeline clips accepted only five legacy easing names even though the resource package already provided deterministic named interpolation curves used by animation keys and camera blends. Authors could not use the existing sine, cubic, back, bounce or elastic curves on camera, actor, animation, IK or custom clips.

## Decision

Cutscene validation accepts every self-contained `resource.Interp` curve and continues to reject `bezier`, which requires key handles that a clip does not carry. `Easing.At` delegates new names to `resource.Interp.Eval`, preserving the legacy curves and exact endpoints. The version 2 schema documents the accepted names, and English and Chinese cutscene guides describe the extension.

## Alternatives considered

- Add separate cutscene-only curve implementations. Rejected because it duplicates the resource interpolation behavior and could drift from animation keys.
- Accept `bezier` with implicit handles. Rejected because a clip has no handle data to define its shape.

## Consequences

Cutscene files can reuse the engine's named interpolation vocabulary with deterministic evaluation and no new runtime dependency. Overshooting curves are available to value motion, while callers that sample paths or blend weights retain their existing bounds. The schema and documentation now expose a larger accepted enum, so tools can author these names directly.
