# Agent Note: Refresh Cave Run Android AAB budget for PR 2903

Status: implemented

## Problem

The Cave Run Android AAB check measured an archive and native library baseline above the previous budget, which still reflected the older 8.14 MiB release.

## Decision

Use the measured 8.55 MiB archive and 7.36 MiB arm64 native library baseline, with the repository's five percent headroom policy. Set the shared budget to 9,412,778 bytes total and 8,101,533 bytes for each ABI and native_libs.

## Alternatives considered

- Raise the limit only by the observed overflow: rejected because it would remove the established headroom policy.
- Remove the new feature from the build: rejected because the feature is part of this PR's intended runtime behavior.

## Consequences

The measured PR artifact passes the AAB gate while retaining the same five percent growth margin used by the existing benchmark. Future size regressions remain visible above the refreshed baseline.

## Verification

The CI size report measured approximately 8.55 MiB total and 7.36 MiB native libraries; the refreshed budget is based on those values and the AAB check can compare the PR artifact against its base.
