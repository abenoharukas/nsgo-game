# Agent Note: Canvas effect chain contract

Status: implemented

## Problem

Effects had no shared canvas composition contract for applying multiple image transforms to sprites, tilemaps or scenes.

## Decision

Add `effects.Effect`, ordered `effects.Chain`, and function adapter over `*image.RGBA`. Chains apply in declaration order and ignore nil effects.

## Alternatives considered

- Per-system effect loops duplicate ordering and nil handling.
- A single monolithic effect prevents reusable composition.

## Consequences

Canvas rendering paths can adopt one composable effect contract. GPU canvas integration and built-in effects remain follow-up work.
