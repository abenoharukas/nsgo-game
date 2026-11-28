# Agent Note: Sprite color matrix contract

Status: implemented

## Problem

Sprite effects supported multiply tint and palette operations but had no reusable hue, saturation, brightness, contrast or grayscale transform shared by CPU and GPU paths.

## Decision

`sprite.ColorMatrix` is a straight-alpha 4x5 RGBA transform with deterministic constructors and matrix composition. Constructors operate in normalized color space, and `Apply` evaluates the transform without allocating.

## Alternatives considered

Adding separate fields for each color adjustment would make composition order implicit and duplicate shader uniforms. A per-pixel custom callback is unavailable on URI/GPU paths and cannot provide a stable shader contract.

## Consequences

Sprite and frame effects can share one matrix representation for enemy variants and accessibility states. Wiring the matrix into existing CPU/GPU effect stages and scene fields remains a later integration step.

## Verification

Tests cover identity, grayscale and inversion reference values. `go tool nsgo test` and `go tool nsgo check` pass for `pkg/sprite`.
