# Copy track runtime

## Problem
Copy track files were accepted but had no effect during playback.

## Decision
Evaluate active copy clips after animation blending and before activation/camera evaluation, applying selected 2D location axes with influence.

## Alternatives considered
Deferring all copy evaluation to renderer would leave camera and subsequent tracks observing stale transforms.

## Consequences
2D timelines now expose deterministic copied positions; rotation, scale, and 3D channels remain follow-up work.
