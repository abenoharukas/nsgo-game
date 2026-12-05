# Agent Note: Cutscene clip easing takes the named resource.Interp eases

Status: implemented

## Problem

A timeline clip's `easing` accepted only `linear`, `easeIn`, `easeOut`, `easeInOut` and `hold`, while animation keys, tweens and the vcam `blendCurve` already took every named `resource.Interp` ease (`sine_*`, `quad_*`, `cubic_*`, `expo_*`, `back_*`, `bounce_*`, `elastic_*`, `smooth`, `step`). An author who wrote `easing: back_out` on a camera `move` or an actor `move3d` got a load error and had to rebuild the motion as an `animation` track, losing path following, facing and the camera actions (#3257).

## Decision

`checkClip` in `pkg/cutscene/format.go` accepts the five legacy names or any name for which `resource.Interp(name).Eases()` is true, so `bezier` (which needs key handles a clip does not have) and unknown names still fail at the clip's `easing` path. The `Clip.Easing` schema tag enumerates the legacy five plus `resource.Interps()` without `bezier`; `TestClipEasingSchemaEnumListsAcceptedNames` keeps the static tag in step with `resource.Interps()`.

`Easing.At` keeps the legacy five on their existing curves (`core.EaseIn`/`EaseOut`/`EaseInOut`, `hold`), so existing cutscenes play bit-identically, and evaluates every other name with `resource.Interp.Eval`. `step` therefore behaves like `hold`.

`back_*` and `elastic_*` return values outside [0, 1] mid-clip. The consumers treat that overshoot as follows:

- Value lerps keep it, because it is the point of those eases: 3D positions and rotations, yaw, the orbit angle, and 2D actor and camera `x`/`y`. The 2D lerps go through `lerpEased` in `pkg/cutscene/timeline.go`, which equals the clamped `lerpFloat32` inside [0, 1] and extrapolates outside it.
- Path lookups clamp the eased progress to [0, 1] (`pathProgress` in `pkg/cutscene/timeline3d.go`) for `dolly` and `move3d` with `path`, so the object stays between the path's start and end instead of wrapping around a closed path.
- Values that must stay valid are held only when the eased progress leaves [0, 1]: a camera `move` keeps FOVY within [1°, 179°] (widened to the endpoints when they lie outside), and a `move3d` scale component does not go below zero (or below a negative endpoint). Applying these only on overshoot keeps legacy easings bit-identical. The 2D camera `zoom` keeps the clamped `lerpFloat32`, so it stays between its endpoints.
- Blend weights of `animation`, `ik`, `aim` and custom clips were already clamped to [0, 1] by `clipBlendWeight`.

The editor clip inspector keeps its five buttons and adds a **More** menu (`cutsceneNamedEasingMenu` in `pkg/editor/cutscene_ui.go`) listing the named interps other than `linear` and `bezier`; it calls the existing `SetCutsceneClipEasing` and shows the selected name on its face.

## Alternatives considered

- Replacing the legacy five with their nearest `resource.Interp` equivalents (`easeInOut` as `smooth` or `cubic_in_out`): one table instead of two, but the curves differ, so every existing cutscene would play differently.
- Clamping the eased progress to [0, 1] everywhere: the simplest guard against invalid values, but it flattens `back_*` and `elastic_*` into curves that stall at the end value, which defeats asking for them.
- Leaving closed paths to wrap: on a loop the wrap is continuous motion past the start point, but on an open path `Point` already clamps, and #3257 asks that path clips never leave the authored stretch, so both kinds behave the same.
- Generating the schema enum from `resource.Interps()` at schema-build time: no static list to drift, but `tools/gameschema` reads enums from struct tags and has no hook for computed enums; the drift test covers the same risk.

## Consequences

Parse accepts a name `resource.Interp` gains later at once, while the static schema tag lags behind; the drift test fails until the tag lists it. `pkg/cutscene/easing_test.go` covers `At` against `Interp.Eval` at five sample points, `step` against `hold`, blend weights in [0, 1] and the schema tag; `pkg/cutscene/easing_seek_test.go` covers Parse on camera, actor, animation and IK clips, the refusal of `bezier` and unknown names, a `back_out` camera move overshooting and landing, path clamping on a closed loop, and the FOV and scale floors; `pkg/editor/cutscene_test.go` covers the inspector menu. The golden render with `bounce_out` from #3257's acceptance list is not part of this change. This extends [the timeline cutscene note](2026-11-25-cutscenes-timeline-yaml.md) and [the 3D timeline note](2026-12-02-cutscenes-3d-timeline.md).
