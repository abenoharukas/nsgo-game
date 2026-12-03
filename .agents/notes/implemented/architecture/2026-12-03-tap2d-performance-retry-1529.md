# Agent Note: Tap2D performance and retry contract

Status: implemented

## Problem

The Tap2D template already had deterministic gameplay and a retry test, but no benchmark or explicit one-fixed-frame assertion. A future asset or startup change could make a retry reload the gameplay group or leave the next tap unplayable without a test showing the regression.

## Decision

Keep the benchmark at the template's fixed-step `run` layer. It resets a game-over run in memory and steps at 60 Hz, so it measures gameplay without renderer or wall-clock noise. Add a headless test that advances exactly one fixed frame after a game-over tap and verifies the next tap scores. Document the commands in both language guides and the template README.

## Alternatives considered

- Measuring first-frame wall time in a unit test would depend on browser download, device scheduling and CI load. The repository's startup budgets cover those measurements at the workflow level.
- Reloading the asset manager during retry would make the test pass while violating the instant-retry contract. The regression test uses the running app and requires the next fixed frame to be playable.

## Consequences

The template now exposes a repeatable fixed-step benchmark and guards the one-frame retry path. Web size and startup measurements remain workflow-level checks because unit tests cannot reproduce browser and device scheduling.
