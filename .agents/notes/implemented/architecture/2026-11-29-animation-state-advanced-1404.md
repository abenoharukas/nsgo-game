# Agent Note: Advanced animation state metadata

Status: implemented

## Problem

State machine files could only point each state at one clip and transitions had no crossfade, switch-mode or priority metadata.

## Decision

`StateDoc` accepts one optional blend-space or nested-machine source in place of a clip. Blend-space axes reference declared float parameters, samples carry finite coordinates and clip names, and modes are limited to `discrete` and `blend`. `TransitionDoc` preserves switch mode, crossfade duration and priority while keeping `onEnd` compatibility, and validates switch values and finite non-negative crossfade durations.

## Alternatives considered

- Encoding blend spaces as generated states would multiply transition edges and make editor graphs hard to maintain.
- Replacing `onEnd` would break existing state files, so additive fields retain compatibility.

## Consequences

Editors and future players can consume richer state intent without changing existing files. Runtime crossfade, travel and nested-cycle validation remain follow-up work.
