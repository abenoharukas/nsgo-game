# Agent Note: PBR material feature flags

Status: implemented

## Problem

The renderer's material value had no common contract for advanced effects such as rim lighting, anisotropy, detail layers, parallax, fades, alpha hash or stencil outlines. Adding each shader variant independently would make validation and pipeline cache keys disagree.

## Decision

`MaterialFeatures` groups optional feature blocks on `render3d.Material`. Each block has explicit ranges and enum types, and `Validate` checks finite values, ordering, and any optional texture/sampler handles. The zero value disables every block, and `Enabled` gives pipeline selection a single feature-presence check. This keeps feature state in the material value before shader integration.

## Alternatives considered

- Independent booleans and loose scalar fields would allow contradictory combinations and make cache-key construction error-prone.
- Adding all feature uniforms to the base 64-byte block would increase every material's bandwidth even when effects are disabled, contrary to the feature-flag requirement.

## Consequences

CPU callers and future shader variants share one validated contract. This slice does not add shader code, extra bind-group layouts, or the stencil second pass. Those remain follow-up integration work and can rely on this contract without changing default materials.
