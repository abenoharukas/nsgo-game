# Agent Note: 3D particle simulation metadata

Status: implemented

## Problem

Particle definitions could not declare a future GPU simulation path or its CPU fallback cap.

## Decision

Add validated `simulation` and `fallbackMaxParticles` fields to 3D particle config while preserving CPU behavior.

## Alternatives considered

- Inferring GPU support from device capabilities hides author intent and fallback policy.
- Separate GPU particle files duplicate effect definitions.

## Consequences

Compute simulators can select explicit metadata without changing existing emitters. GPU simulation and capability dispatch remain follow-up work.
