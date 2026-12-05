# Agent Note: Apply scene environment glow in deterministic image rendering (#3237)

Status: implemented

## Problem

Scene files could validate `environment.glow` and resolve its bloom settings, but the deterministic `scenemodel.RenderImage` path returned the pre-glow image. Headless tools therefore ignored an author-visible environment setting.

## Decision

`RenderImage` applies the existing `postfx.Bloom` reference implementation after the scene render whenever `environment.glow` is present. It passes the scene threshold, intensity, and radius uniforms, preserving the existing image API and keeping the no-glow path unchanged. GPU renderer integrations continue to own HDR target and pass scheduling through `Environment.Bloom` and `HasBloom`.

## Alternatives considered

- Rebuilding the full GPU `PostStack3D` inside `RenderImage`: rejected because this path is intentionally deterministic and headless, while the reference implementation avoids device-specific resources.
- Applying bloom to every image: rejected because scenes without glow must remain byte-for-byte compatible.

## Consequences

Headless image output now reflects authored glow and can be tested without a GPU. The reference pass adds CPU work only for scenes that opt into glow.
