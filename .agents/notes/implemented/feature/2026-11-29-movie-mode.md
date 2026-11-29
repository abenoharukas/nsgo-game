# Agent Note: Deterministic movie frame capture

Status: implemented

## Problem

The loop can step and draw synchronously, but no development API writes every
frame at a fixed output rate. Screen recording therefore drops slow frames and
cannot reproduce a captured sequence.

## Decision

`gamedebug.RecordMovie` advances a loop by `loop rate / output FPS` fixed steps,
captures one complete PNG through a callback, and writes zero-padded frame names
and a deterministic versioned YAML manifest. It waits for each callback and
refuses rates that are not divisible by the requested FPS. Release builds
return an explicit unavailable error.

## Alternatives considered

- Encoding video inside the repository was rejected because it adds a large
  binary dependency. The API writes image sequences for external ffmpeg use.
- Driving wall-clock display frames was rejected because it reintroduces frame
  drops and nondeterministic simulation timing.

## Consequences

Movie captures are reproducible and suitable for visual regression or later
encoding. The caller supplies the complete capture callback, so integrating a
window or offscreen surface remains a game-specific concern. Audio mixing and
editor/MCP controls remain follow-up work.
