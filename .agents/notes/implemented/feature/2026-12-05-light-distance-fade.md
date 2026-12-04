# Agent Note: Light distance fade

Status: implemented

## Problem

Scene light fade fields parsed and validated but had no runtime effect, so point and spot lights stayed fully bright at every camera distance.

## Decision

Scenemodel evaluates a smoothstep light multiplier from `FadeSettings.Begin` and `Length` using the light-to-camera distance. A zero length is a hard cutoff. Shadow fading uses the optional `Shadow` start and is bounded by the light multiplier. Directional lights reject non-zero fade settings because their distance is undefined.

## Alternatives considered

Applying fade in the shader was considered, but the camera distance and light selection already occur on the CPU while building light rigs and clusters. CPU-side fading also removes lights whose factor reaches zero and keeps existing shader contracts unchanged.

## Consequences

Point and spot rig and cluster intensities now vary deterministically with camera distance. Existing lights without fade retain their prior values. Shadow strength fields remain a follow-up for partial local-shadow opacity.
