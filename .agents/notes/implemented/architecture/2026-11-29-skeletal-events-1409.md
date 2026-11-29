# Agent Note: skeletal animation events

Status: implemented

## Problem

Skeletal clips had no deterministic callback markers for footsteps, impacts or gameplay timing.

## Decision

Add `AnimationEvent` markers and a `Skeleton.OnEvent` callback that fires when fixed-step playback crosses each marker.

## Consequences

Gameplay can react to authored event times without reading private playback state. Existing rigs and playback remain compatible.

## Alternatives considered

- Poll animation time from game code, which duplicates timing and drifts at loop boundaries.
- Fire events during seeking, which would make editor scrubbing mutate gameplay state.
