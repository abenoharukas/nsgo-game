# Agent Note: Cutscene 3D camera target

Status: implemented

## Problem

3D games could not expose their game-owned camera to the timeline player, so a cutscene had to be written directly against scene3d camera code.

## Decision

`TimelineTarget.Scene3D` and `TimelinePlayer.Camera3D` expose a deterministic integration point for a game-owned `scene3d.Camera`. Existing 2D timeline tracks remain unchanged while 3D shot systems can drive the returned pose.

## Alternatives considered

- Add complete 3D shot and actor tracks in this change. Those depend on path3d, animation-state and editor work tracked separately, so this slice establishes the camera boundary first.
- Require the timeline to own the renderer and camera. Games already own scene3d rendering, so returning a camera pose keeps ownership explicit.

## Consequences

3D games can sample and apply a timeline camera without changing their renderer. Full 3D clip types, editor authoring and template coverage remain follow-up work.
