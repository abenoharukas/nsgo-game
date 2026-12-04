# Agent Note: Environment glow resolution

Status: implemented

## Problem

Scene environment glow settings were validated but discarded before reaching the renderer.

## Decision

Scenemodel resolves `GlowDoc` into a validated `render3d.BloomConfig` and exposes `Environment.HasBloom` when intensity is positive. The existing bloom pass remains responsible for scheduling and compositing.

## Alternatives considered

Duplicating bloom parameters in scenemodel was rejected because render3d already owns validation and post-process defaults. Scheduling the pass inside environment construction was rejected because target ownership belongs to the renderer.

## Consequences

Render integrations can consume one validated bloom configuration without re-reading scene documents. Omitted glow values currently retain their zero-valued scene-format semantics for intensity and threshold.
