# Agent Note: Cutscene signal markers

Status: implemented

## Problem

Timeline games had to maintain parallel time tables for world events because cutscenes had no authored signal markers.

## Decision

Signal tracks add deterministic authored event markers to timelines. `TimelineTarget.OnSignal` fires once while stepping across a marker, including a marker at the current seek boundary, while seeking remains side-effect free. Fired markers reset when playback resets.

## Alternatives considered

- Poll `TimelinePlayer.Time` from game code. Polling duplicates timeline timing and drifts when clips are retimed.
- Fire callbacks during `Seek`. Seeking is used for previews and scrubbing, so callbacks would mutate game state unexpectedly.

## Consequences

Games can author event timing in the cutscene file and receive each marker once during playback. Skip, activation and custom tracks remain follow-up extensions.
