# Agent Note: HDR sky radiance resolution

Status: implemented

## Problem

HDR environment panoramas were always reduced to a 32-pixel cubemap before the skybox was drawn, so high-resolution panoramas lost visible detail. The existing `radianceSize` field had no effect on rendered HDR skies.

## Decision

Build the visible HDR sky cubemap at `radianceSize` when supplied. With the field omitted, derive the face size from one quarter of the panorama width and clamp it to 16 through 1024 pixels. Keep a separate 32-pixel cube for irradiance and prefiltered IBL so lighting cost remains bounded.

## Alternatives considered

- Using the large visible cubemap for IBL would make build time and memory scale with backdrop resolution.
- Resampling the panorama only at draw time would leave the existing skybox upload path unable to preserve high-frequency features.

## Consequences

HDR sky backgrounds preserve panorama detail at the requested resolution while IBL remains deterministic and bounded. Gradient and color skies keep their existing behavior.
