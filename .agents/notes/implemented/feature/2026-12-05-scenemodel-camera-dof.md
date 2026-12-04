# Agent Note: Render scene camera depth of field through the post stack

Status: implemented

## Problem

Camera `dof` fields are validated by sceneformat but ignored by scenemodel. RenderImage discards depth after drawing, so a scene author cannot get depth-aware blur from the declarative camera settings.

## Decision

Resolve camera depth of field with render3d defaults for omitted focus fields and scale `maxBlur` in output pixels. RenderImage enables a single-sampled `PostStack3D` only when the selected camera has non-zero maxBlur, stores a Depth32Float scene target, and applies the DOF pass into the output. Reject MSAA with DOF because the pass requires single-sampled depth. Keep the existing direct path for cameras without DOF.

## Alternatives considered

- Always rendering through a post stack was rejected because it changes existing no-post images and adds work to every frame.
- Keeping Depth24Plus was rejected because the depth-of-field pass requires a filterable float depth texture.

## Verification

- Camera and Built resolvers return valid render3d configurations with defaults and pixel scaling.
- RenderImage blurs scenes with DOF, preserves the direct path without it and reports an MSAA conflict.
- English and Chinese camera/rendering docs, tests, a note and changelog describe the behavior.

## Consequences

RenderImage must store both color and depth for the offscreen pass, and the post stack's output must remain deterministic on the software GPU.
