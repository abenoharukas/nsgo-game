# Agent Note: Deterministic 2D particle forces

Status: implemented

## Problem

The 2D emitter supported gravity but could not slow particles or create radial and vortex-like motion without custom per-particle code.

## Decision

`Emitter` adds optional damping, radial acceleration and tangential acceleration ranges. Forces are applied during the existing fixed-step update after gravity and before movement. Zero values preserve current files and behavior.

## Alternatives considered

- **Expose only a callback per particle**: flexible but allocates or couples game code to internal particle iteration.
- **Use nondeterministic noise immediately**: rejected because replayed particle motion must remain deterministic from the emitter seed and fixed-step sequence.

## Consequences

Fire, explosions and vortex effects can be authored through emitter fields. Turbulence, flipbooks, prewarm, image emission and attractor shapes remain follow-up work.

## Verification

`TestParticleRadialForceMovesOutward` checks force-driven velocity in a fixed step. Particle package check and focused test pass.
