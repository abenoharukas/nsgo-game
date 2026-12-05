# Agent Note: Scene lights take a blackbody color temperature in Kelvin

Status: implemented

## Problem

A scene file's 3D `light` could only be tinted with a CSS `color`, while lighting is normally specified in Kelvin (Blender's Blackbody node, Unity's `Light.colorTemperature`, Godot's `light_temperature`, "2700 K tungsten key"). Agents authoring scenes as text had to hand-convert Kelvin to a hex string with ad-hoc approximations, which gave inconsistent tints between scenes, and strict parsing refused a `temperature:` field outright (#3231).

## Decision

`sceneformat.LightDoc.Temperature` is an optional `*float32` in Kelvin. `validateLight` refuses non-finite values and values outside [1000, 40000] with a field error at `light.temperature`; nil leaves the light untinted. The field goes through every place that handles a `LightDoc` field by field: `Clone`, the three-way `Merge` and `lightEqual`, `LightmapSceneHash`, and the published `scene.v4.json`.

`render3d.BlackbodyColor(kelvin)` turns a temperature into a linear-sRGB tint. It integrates Planck's law against the CIE 1931 2-degree color matching functions (the CIE table at 5 nm from 360 to 830 nm, `cie1931CMF`), converts XYZ to linear sRGB with the IEC 61966-2-1 matrix, clamps negative channels to 0 and divides by the largest channel, so the result's largest channel is exactly 1. Inputs are clamped to [1000, 40000] and NaN gives 1000. The integration is evaluated per call in float64 with `math.Expm1`, which is pure Go on every platform the renderer runs on, so a given Kelvin value yields the same bits everywhere and headless renders stay reproducible.

A light's shaded color is its linear CSS color multiplied component-wise by `BlackbodyColor(temperature)`; intensity is unchanged, so the temperature changes hue and the brightest channel keeps the light's intensity. `scenemodel.lightLinearColor` does this for `LightRig`, `LightRigNear`, `SceneLights` and `ShadowLights`, and `lightbake.lightLinearColor` does the same for static lights, so baked and real-time lighting agree.

`LightmapSceneHash` writes a `temperature` tag and the value only when the field is set. Scenes without a temperature keep the hash their baked lightmaps were stamped with, so no existing lightmap goes stale when this lands; the length-prefixed tag keeps a set temperature distinct from the tag that follows a light. The MCP software preview's `builtSignature` writes the temperature (0 when unset, which validation never allows as a value), so a temperature edit rerenders the preview.

## Alternatives considered

- Tanner Helland's curve fit, which the first version of this change used: a few lines and no table, and widely copied. It fits gamma-encoded 8-bit sRGB rather than linear light, so multiplying it into a linear color washes the tint out, and it only matches the CIE result to a few percent; the first version also passed raw Kelvin where the fit expects Kelvin/100, which turned 2700 K blue. The CIE integration is the reference the fit approximates, costs 95 table rows, and is what the issue's 1e-3 tolerance is measured against.
- A precomputed table of colors at fixed Kelvin steps with linear interpolation: one lookup per call instead of 95 exponentials, but it adds an interpolation error on top of the CMF data and needs a generator kept in sync. Lights are converted once per frame per light, so per-call integration is cheap enough and has no interpolation error.
- Folding the temperature into `color` at load time, so the renderer sees one color: no change to the light paths, but an editor round trip would lose the authored Kelvin value and "warm the key by 500 K" would again become a hex edit.
- Bumping the lightmap hash tag to `-v2` and always writing the temperature: simpler framing, but it would mark every existing baked lightmap stale for a field those scenes do not use.

## Consequences

Scene authors and agents write `temperature: 2700` on a light and get the same tint in real-time shading, baked lightmaps and the MCP preview; runtime Go users can call `render3d.BlackbodyColor` directly. Below about 2000 K the blackbody locus is outside the sRGB gamut, so blue clamps to 0 and the hue there is the nearest in-gamut red-orange rather than the exact chromaticity. Ambient and sky colors, animated temperatures and physical light units are not covered.

`pkg/render3d/blackbody_test.go` compares eight temperatures with values integrated independently from the 1 nm CIE table (tolerance 1e-3) and checks channel ordering, a monotonic B/R ratio and clamping. `pkg/sceneformat/light_temperature_test.go` covers the round trip, the bounds, clone, hash and merge; `pkg/scenemodel/light_temperature_test.go` checks every light path and renders the issue's repro scene against `testdata/golden/light_temperature.png`, and lights without a temperature keep their exact color, so existing goldens do not move.
