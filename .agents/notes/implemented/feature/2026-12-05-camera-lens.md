# Agent Note: Camera focal length and lens shift

Status: implemented

## Problem

Scene cameras could only state a vertical field of view in degrees and a symmetric window. Shots set up in Blender or described as "a 35 mm lens" had to be converted by hand, and the conversion depends on the frame's aspect: Blender fits the sensor width to the larger frame dimension, so one hard-coded `fov` cannot frame the same shot at 16:9 and 9:16. Authored shots also could not shift the image without rotating the camera.

## Decision

A perspective `Camera3DDoc` takes either `fov` or `focalLength` (millimetres), with optional `sensorWidth` and `sensorHeight` (default 36 by 24, Blender's defaults) and `sensorFit` (`auto`, `horizontal`, `vertical`; empty means `auto`). The two forms are mutually exclusive, the sensor fields require `focalLength`, and orthographic cameras refuse all four. The lens stays in the document as authored and is resolved only when a frame's aspect is known, through `Camera3DDoc.FOVYDegrees(aspect)`. The math lives in one place, `scene3d.FOVYFromFocalLength`, which `sceneformat` calls, so `scenemodel.Camera.SceneCamera`, the cutscene's `camera3DFromDoc` and the editor all agree.

Fit rules, with `aspect` as width over height: `horizontal` gives `fovY = 2*atan(tan(fovX/2)/aspect)` with `fovX = 2*atan(sensorWidth/(2*focalLength))`; `vertical` gives `fovY = 2*atan(sensorHeight/(2*focalLength))`; `auto` is `horizontal` when `aspect >= 1` and otherwise applies the sensor width to the frame height.

`scene3d.Projection` gains `ShiftX` and `ShiftY`. Both slide the perspective or orthographic window by a fraction of the larger frame dimension, as Blender's lens shift does; `Matrix` builds an off-centre projection through `math3d.PerspectiveOffCenter` or a shifted `math3d.Ortho`. Scene cameras carry them as `shiftX` and `shiftY` on either projection kind. Zero shifts take the old symmetric code path.

## Editor

The inspector shows a focal length field instead of the FOV field when a camera has `focalLength`. Setting `fov` or switching to orthographic clears the lens fields, so every edit the inspector offers keeps the camera valid. The frustum gizmo and its FOV handle resolve the lens against the viewport aspect and draw the shifted window; dragging the FOV handle of a focal-length camera rescales `focalLength` rather than writing `fov`, since every fit makes the focal length inversely proportional to `tan(fovY/2)`. When the viewport looks through a shifted scene camera, picking and overlays apply the same shift. The exported `HandlePosition3D` has no viewport size and assumes a 16:9 frame; the viewport passes its own aspect internally.

## Alternatives considered

- Converting `focalLength` to `fov` on load: simpler for every reader, but the result is only right for one aspect, which defeats the reason for authoring a lens.
- Resolving the lens inside `scenemodel` only: the cutscene and the editor would each need their own copy of the fit rules, and copies drift.
- Rotating or translating the camera instead of a lens shift changes perspective and does not preserve architectural verticals.
- Applying a post-render image offset would leave culling and picking inconsistent with the displayed frame.

## Consequences

Scenes that set only `fov`, or neither field, resolve to exactly the same FOVY as before, and zero shifts keep the previous matrices bit for bit. Non-zero shifts affect projection, frustum, picking and every render path that consumes `Projection.Matrix`. Cutscene camera clips still take only `fov` and `fromFov`; `focalLength` and `fromFocalLength` on clips, which issue #3278 also asks for, are not part of this change.
