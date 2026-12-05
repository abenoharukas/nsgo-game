# Agent Note: Timeline animation tracks for 3D lights

Status: implemented

## Problem

3D timeline animation tracks updated object transforms but could not drive the light attached to a scene object, preventing authored lighting changes during cutscenes. A clip keying `light.intensity` loaded, played and did nothing, and `colors:` tracks were never sampled by the timeline player.

## Decision

Index built scene lights by object ID and apply `light.intensity`, `light.range`, `light.innerCone`, `light.outerCone` and the color track `light.color` through the same weighted animation evaluation used by object fields. Each sample writes the object's `sceneformat.LightDoc`, which exists in 2D and 3D mode alike.

Values blend unclamped, so a property's blend base is its own previous value and the result does not depend on track order. Intensity and range are kept non-negative as they are written (that depends only on the property itself). Once every clip has been evaluated, `evalAnimations` clamps the cones of each written spot light (outerCone in (0, 90], innerCone in [0, outerCone), the outer cone wins) and copies the doc to `scenemodel.Light.Doc`, which the renderer reads every frame.

`light.color` blends in linear light, the space the renderer shades in, and writes a canonical CSS string with `animclip.FormatColor`.

Snapshots restore the light document in place and resynchronize the built copy, so `Seek` back, `Reset` and the end of a clip without `hold` return the scene's light.

When a timeline with a scene loads an animation clip, a `light.*` track is refused with a `TimelineFieldError` naming the clip file, track and property if the target has no light, a cone is keyed on a non-spot light, `light.range` is keyed on a directional light, the property is unknown, or the track type does not match (keys for numbers, colors for `light.color`). The `light.` prefix is reserved for the typed light field, as scene parameters already treat it.

## Consequences

Light animation now follows timeline easing, seeking and reset semantics, the built light never holds a value `LightDoc` validation would refuse, and an author learns at load time that a light track cannot apply. A component named `light` can no longer be animated through `light.<field>`.

A light with `bake: static` is still skipped by the renderer when the scene carries lightmaps and a baked probe grid; the timeline has no warning channel, so animating such a light is not reported.

## Alternatives considered

A separate light track kind would duplicate animation clip loading and easing behavior and would not compose with existing property tracks.

Clamping after every sample was rejected: the clamp wrote into the value the next cone sample blends from, so swapping the innerCone and outerCone tracks changed the result.

Blending colors on sRGB bytes was rejected because a fade between two colors dims in the middle once the renderer converts to linear light.
