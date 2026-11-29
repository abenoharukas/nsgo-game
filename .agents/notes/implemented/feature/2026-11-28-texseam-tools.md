# Agent Note: Deterministic texture seam and map tools

Status: implemented

## Problem

The renderer consumes normal maps and roughness-related texture data, but the repository had no deterministic way to check tile seams or derive maps from an ordinary image (issue #1942).

## Decision

`pkg/tooling/texseam` provides a ratio-based wrap check with a `1.3` default threshold (`Check`, `CheckWithThreshold`), edge repair that feathers opposite edges toward their average (`Fix`), a center-cross merge that keeps an edited tile only inside a feathered band (`Merge`), luminance height with a box blur (`Height`), central-difference normals (`Normal`), and inverted contrast-stretched roughness (`Roughness`). Every function is pure Go over `image.Image` and gives byte-identical output for the same input.

- **Sampling past the edges is explicit**: `Height` and `Normal` take a `SampleMode`. `Wrap` samples the opposite edge, so a seamless tile's blurred height and normal map stay seamless; `Clamp` repeats the edge pixel for sprites. A clamp-only blur would put a seam back into the derived maps of a tile that passed `Check`.
- **The green channel is explicit**: `Normal` takes a `GreenAxis`, because the two consumers in this repository disagree. `render3d`'s `NormalTexture` is glTF (+Y up, -V; `pkg/render3d/material.go`), while `lights2d.ShadeNormalMap` dots the decoded normal with a light vector in screen space where y grows downward (`pkg/lights2d/normalmap.go`). `GreenUp` serves the first and `GreenDown` the second; both encode a flat area as `(128, 128, 255)`.

## Alternatives considered

- **Leaving seam repair and map authoring to external image tools**: no code to maintain, but output varies by tool and platform and does not run in headless builds.
- **Asking the generator for normal and roughness maps**: one less local step, but it adds a nondeterministic model call per map, so maps are derived locally from the same height image.
- **One fixed green convention**: a simpler signature, but either `render3d` materials or `lights2d` sprites would light from the wrong vertical side; flipping the channel by hand afterwards is easy to forget.
- **Rolling the tile 50% and cross-fading the center cross, as the issue describes**: keeps edge detail intact, but this slice repairs edges in place, which keeps the tile's framing; a rolling repair can be added beside `Fix` when `game tex -seamless-fix` lands.

## Consequences

- **Benefits**: texture processing is reproducible and usable without an AI service, by an artist's hand-painted tile as much as by a generator.
- **Costs and gaps**: `Fix` averages the two edge pixels, so the wrap seam becomes two equal columns and rows rather than a reconstructed transition. This slice adds `game tex` checks and derived-map PNG outputs. Power-of-two resizing, material sidecar drafts, the Generated Assets **Tiles seamlessly** check, and material sidecar map fields remain follow-up slices coordinated with #1748 and #1384.
