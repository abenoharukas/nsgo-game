# Joint3D scene component schema

The scene format now registers `joint3d` alongside the built-in physics components. The schema exposes the seven runtime joint kinds and shared anchors, axes, limits, motors, drives, break thresholds, and collision settings so validation and generated schemas can describe authored constraints. Runtime construction remains a follow-up because it requires resolving bodies after the scene walk.
