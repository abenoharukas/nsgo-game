# Agent Note: sprite color matrix

Status: implemented

## Problem

Sprite tinting could multiply colors but could not express grayscale, brightness, inversion or hue transforms.

## Decision

Add a row-major straight-alpha `ColorMatrix` with identity, grayscale, brightness, invert and hue rotation constructors.

## Consequences

CPU sprite and future GPU effect paths can share exact transform semantics.

## Alternatives considered

- Add separate per-effect fields, which duplicates matrix math.
- Require palette variants for each state, which multiplies art assets.
