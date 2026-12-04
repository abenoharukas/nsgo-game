# Agent Note: Light color temperature

Status: implemented

## Problem

Scene lights only accepted an sRGB color string. Authors who specified photographic or daylight temperatures had to convert Kelvin values themselves, which produced inconsistent tints across scenes and tooling.

## Decision

`sceneformat.LightDoc` accepts an optional `temperature` value in the inclusive range 1000–40000 K. `render3d.BlackbodyColor` deterministically maps that value to normalized linear-sRGB, and `scenemodel` and lightmap baking multiply the authored linear color by that tint. The largest channel is normalized to one so temperature changes hue without changing the configured intensity. Values outside the range, including non-finite values, are rejected during scene validation.

## Alternatives considered

A CSS-only convention was considered because it required no schema change, but it leaves Kelvin conversion to every author and renderer. Full spectral integration was considered, but a compact deterministic Planckian-locus fit is sufficient for the scene-light tint while avoiding a large runtime lookup table.

## Consequences

Scene YAML, generated schemas, runtime light rigs, and baked-light inputs share one temperature contract. Existing lights without `temperature` keep their previous colors. The approximation is a chromaticity fit rather than a spectral renderer, so it is intended for tinting rather than physical radiometry.
