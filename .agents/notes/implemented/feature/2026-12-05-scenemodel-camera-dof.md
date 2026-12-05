# Agent Note: Render scene camera depth of field through the post stack

Status: implemented

## Problem

Camera `dof` fields are validated by sceneformat but ignored by scenemodel. RenderImage discards depth after drawing, so a scene author cannot get depth-aware blur from the declarative camera settings (#3238). RenderImage also has two paths since the HDR post target ([2026-12-05-scenemodel-hdr-post-target.md](2026-12-05-scenemodel-hdr-post-target.md)): the direct RGBA8 path and the HDR path a scene with `environment.adjustments` or `RenderImageOptions.HDR` takes. A blur wired into only one of them silently disappears on the other, which is the no-op the issue was filed about.

## Decision

`Camera.DepthOfField(cam, pixelScale)` resolves a camera's `dof` with render3d's defaults for omitted `focusDistance` and `focusRange`, treats `maxBlur` as an output-pixel radius scaled by `pixelScale`, and reads the clip planes and projection kind from the camera's own projection. `Built.ActiveDepthOfField` does the same for the active camera.

RenderImage resolves the selected camera object, the one `CameraID` names or the active camera, and its depth of field before choosing a path, and refuses MSAA when depth of field is on, so the check holds on both paths. The direct path renders through a single-sampled `render3d.PostStack3D` with a Depth32Float depth texture when depth of field is on. The HDR path creates its `PostTarget` with Depth32Float depth, runs `render3d.DepthOfFieldPass` from the linear HDR color into a second texture in the target's color format, and tone-maps that texture with `PostTarget.ResolveTexture`, so the blur happens in linear light before grading. Cameras without depth of field keep both paths byte for byte as before.

## Alternatives considered

- Always rendering through a post stack was rejected because it changes existing no-post images and adds work to every frame.
- Keeping Depth24Plus was rejected because the depth-of-field pass requires a filterable float depth texture.
- Refusing depth of field on the HDR path with an error was considered because it is the smallest change, but a graded scene with a focused camera is an ordinary scene, and RenderImage picks the HDR path on its own from `environment.adjustments`, so the author would get an error for a combination nothing in the format forbids.
- Applying depth of field after the tone map on the HDR path was rejected because the gather would then average graded display values, and the result would differ from the editor and runtime order of blur before grade.

## Consequences

RenderImage stores both color and depth when depth of field is on, and its output stays deterministic on the software GPU. Tests cover a focused box that stays near the sharp render while the horizon blurs, a far focus that blurs the box, two identical runs, `maxBlur: 0` matching the direct render, `CameraID` picking that camera's own `dof`, the graded and `HDR` paths keeping the blur, the MSAA refusal on all three routes, and the resolvers for defaults, pixel scale, orthographic cameras and the active camera. A caller with its own passes (editor viewport, kiln) uses the resolvers with `DepthOfFieldPass` or `PostTarget.ResolveTexture` as docs/en/scenemodel.md describes.
