# Agent Note: Apply glTF skins while building scene models

Status: implemented

## Problem

`scenemodel.Build` loaded skinned glTF nodes but ignored their skin index, so model geometry stayed in bind pose even when joint nodes and inverse bind matrices were present.

## Decision

Apply each primitive's joint world matrix multiplied by its inverse bind matrix to positions and normals while building the bind-pose render mesh. Keep the existing CPU mesh and renderer contracts.

## Alternatives considered

GPU skinning would require a new scene renderer vertex layout, skin uniform ownership, animation updates, and shadow-path support. CPU bind-pose deformation keeps this issue local and deterministic.

## Consequences

Skinned scene models now appear in their authored bind pose with joint transforms applied. Runtime animation remains outside this focused change.

## Verification

- `go tool nsgo check ./pkg/scenemodel`
- `go tool nsgo test ./pkg/scenemodel -count=1`
- `go tool nsgo test ./pkg/scenemodel -run TestSkinPrimitive -count=1`
