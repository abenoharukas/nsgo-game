# Agent Note: Per-material unlit shading

Status: implemented

## Problem

Material files exposed `unlit`, but scenemodel discarded it and always used the lit pipeline.

## Decision

Preserve the flag in the runtime material, prepare unlit pipelines when any part needs them, and select the pipeline per part.

## Consequences

Mixed lit and unlit materials now render correctly in one scene. Editor-wide shading controls continue to work for materials without an explicit override.

## Alternatives considered

Changing the renderer-wide shading mode would make mixed materials impossible, so per-part selection was chosen.
