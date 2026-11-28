# Agent Note: Color grading and exposure scene settings

Status: implemented

## Problem

Scene environments had no text representation for color grading, LUT selection, adapted exposure or screen-space reflection controls.

## Decision

`EnvironmentDoc` carries nested `ColorAdjustDoc`, `AutoExposureDoc` and `SSRDoc` values. LUTs must use project-relative paths. Validation checks ordering, non-negative controls and finite-compatible ranges before renderer setup.

## Alternatives considered

- Keeping these values in renderer-only options would make scene previews and shipped scenes diverge.
- A free-form post-process map would prevent schema tooling from validating LUT paths and effect limits.

## Consequences

Scene files can carry color, exposure and SSR intent for future post-stack integration. LUT decoding, luminance adaptation and SSR passes remain follow-up work.
