# Agent Note: Material cull and depth state

Status: implemented

## Problem

Material files accepted cull and depth settings but scenemodel ignored them, leaving every material on back-face culling with depth testing and implicit opaque depth writes.

## Decision

Scenemodel maps material cull, depth-test, and depth-write settings into draw-pipeline bits. Pipeline creation decodes those bits into GPU culling and depth state while preserving the existing defaults for glTF and materials that omit the fields.

## Alternatives considered

Adding separate pipeline types per material was rejected because render state is already selected per draw through `PipelineID`. Expanding the shader or uniform contract was unnecessary because culling and depth state are fixed-function GPU pipeline properties.

## Consequences

Material files can render front-culled, double-sided, depth-tested, and depth-write-disabled geometry through the scene renderer. Pipeline caches have more combinations and therefore allocate larger fixed pipeline arrays.
