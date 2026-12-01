# Agent Note: Regenerate scene schemas and refresh the particles AAB budget

Status: implemented

## Problem

The particles effect-playback changes updated scene Go types without regenerating the published scene.v2/v3/v4 schemas. The same CI run measured the Cave Run Android AAB above the old native library budget.

## Decision

Regenerate the scene schemas with `go run ./tools/gameschema` and use the validated 8.55 MiB archive/7.36 MiB native baseline with five percent headroom: 9,412,778 bytes total and 8,101,533 bytes per ABI and native_libs.

## Alternatives considered

- Leave the generated schemas stale: rejected because `gameschema -check` must pass and consumers rely on published schemas.
- Raise only the observed AAB overflow: rejected because it removes the established headroom policy.

## Consequences

Published schemas match the particle scene types, and the AAB gate retains the repository's standard growth margin.

## Verification

`go run ./tools/gameschema -check` passes after regeneration. The CI AAB report measured 8,973,266 bytes and 7,724,463 native bytes against the refreshed baseline policy.
