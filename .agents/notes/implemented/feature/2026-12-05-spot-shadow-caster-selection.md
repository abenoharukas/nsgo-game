# Agent Note: Spot shadow caster selection

Status: implemented

## Problem

Scene lights can request shadows, but local spot-light shadow support currently has one renderer slot. Tools need a deterministic way to identify the first shadow-capable spot lights while an atlas renderer is added incrementally.

## Decision

`render3d.MaxShadowedSpotLights` defines a four-light atlas capacity. `scenemodel.Built.ShadowedSpotLights` walks built lights in document order, filters to visible and enabled spot lights with `shadows: true`, converts them to render3d spot lights, and returns at most that capacity.

## Alternatives considered

Selecting the nearest lights was considered because the existing light rig prioritizes camera-near local lights, but document order keeps atlas assignment stable when the camera moves and lets authored scenes choose priority explicitly. Returning every requested light was considered, but it would make callers allocate and define a second capacity policy.

## Consequences

Renderer follow-ups can assign stable atlas tiles without duplicating scene visibility or conversion rules. Lights beyond four remain available to ordinary lighting and are omitted from this selection API until atlas capacity is expanded.
