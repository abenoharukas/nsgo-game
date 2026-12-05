### Added

- `game/sceneformat`: a perspective scene camera can set `focalLength` in millimetres instead of `fov`, with optional `sensorWidth`, `sensorHeight` (default 36 by 24) and `sensorFit` (`auto`, `horizontal` or `vertical`, Blender's fit rule), and `Camera3DDoc.FOVYDegrees(aspect)` resolves it for a frame's aspect; `scenemodel` cameras, the cutscene's initial and `useCamera` cameras, the editor's frustum gizmo and its FOV handle all use the resolved lens (#3278).
- `game/scene3d`: `Projection.ShiftX` and `ShiftY` slide perspective and orthographic windows by a fraction of the larger frame dimension, scene cameras take them as `shiftX` and `shiftY`, and `FOVYFromFocalLength` converts a focal length and sensor to a vertical field of view (#3313).
