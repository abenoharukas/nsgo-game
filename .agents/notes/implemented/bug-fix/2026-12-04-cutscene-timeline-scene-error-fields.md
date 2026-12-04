# Agent Note: TimelinePlayer scene mismatch errors carry field paths

Status: implemented

## Problem

`cutscene.NewTimelinePlayer` rejected several timeline setup failures with plain formatted errors. Editors and headless preview tools had to parse track and clip indices from message text, while parse-time cutscene validation already exposed structured field paths.

## Decision

Timeline setup validation returns `cutscene.TimelineFieldError` with a `tracks[i]` or `tracks[i].clips[j]` field path. Its `Error` method preserves each existing message, and its `As` method exposes an equivalent `*loaderr.Error` for callers that use the loader error contract. 2D and 3D actor, camera, dimension, scene-version, Path3D, activation, animation, control, particle, custom-target and IK checks identify the relevant target, action, resource or joint field. Nested cutscene path, cycle, depth and instance-limit failures, particle and animation loads, and custom track factory refusals use the same contract. Path and resource failures retain their original cause through `Unwrap`.

## Alternatives considered

- Returning `*loaderr.Error` directly was rejected because its standard rendering prefixes the field path and would change the established error text.
- Adding a regular-expression parser to editor tooling was rejected because every caller would duplicate fragile knowledge of the timeline message format.

## Consequences

Callers can use `errors.As` or `loaderr.As` to locate a timeline setup failure without parsing text, while existing user-facing messages remain byte-for-byte compatible. The dedicated error type adds a small public API surface and timeline checks must keep their field paths aligned with the cutscene document schema.
