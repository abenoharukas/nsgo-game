# Agent Note: HDR tone-map requirement detection

Status: implemented

## Problem

[The scenemodel HDR post target](2026-12-05-scenemodel-hdr-post-target.md) applies `environment.adjustments` and its LUT only when a scene is drawn through a `PostTarget`; a `Renderer` drawing straight to the screen leaves them out. `RenderImage` chose its path by inspecting the source document (`doc.Environment.Adjustments != nil`), and a render loop driving `RecordScene` itself had no public way to make the same choice, so it had to copy that rule and could drift from it (#3236).

## Decision

`scenemodel.Environment.RequiresToneMapPass` reports `ColorAdjust.Enabled || LUTImage != nil` on the built environment. `Build` sets `ColorAdjust.Enabled` exactly when the scene sets `adjustments`, and only then decodes `LUTImage`, so for a built scene this is the same condition `RenderImage` used before. `RenderImage` now calls it (`opts.HDR || (built.Environment.RequiresToneMapPass() && opts.Shading == ShadingLit)`), so the rule lives in one place. Including `LUTImage` also covers an `Environment` a caller assembles by hand with a LUT but no enabled adjustments, which `PostTarget` would still upload and apply.

## Alternatives considered

- **Keep the document check in `RenderImage` and add the method beside it**: two copies of the rule that can diverge, the problem this note is about.
- **Check `ColorAdjust.Enabled` alone**: equivalent for built scenes, but misses a hand-built environment that carries only a LUT.
- **Always draw through a `PostTarget`**: rejected in the post target note, because it moves every unadjusted golden by up to 2/255 per channel.

## Consequences

- **Benefits**: `RenderImage` and any render loop choose the HDR path by the same rule; unadjusted scenes keep the byte-identical in-shader path.
- **Costs**: none at runtime; the check reads two fields of the built environment.
- **Testing**: `TestEnvironmentRequiresToneMapPass` covers the empty environment, enabled adjustments, a LUT alone, and built scenes without an environment, without adjustments, and with adjustments; the existing `post_target_test.go` goldens cover `RenderImage` choosing the graded path.
