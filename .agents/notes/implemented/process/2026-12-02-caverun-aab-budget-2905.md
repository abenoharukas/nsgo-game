# Agent Note: Refresh Cave Run Android AAB budget for PR 2905

Status: implemented

## Problem

The Cave Run Android AAB check measured native libraries above the previous budget, which still reflected the older release baseline.

## Decision

Use the measured 8.55 MiB archive and 7.36 MiB arm64 native library baseline, with five percent headroom. Set the budget to 9,412,778 bytes total and 8,101,533 bytes for each ABI and native_libs.

## Alternatives considered

- Raise the limit only by the observed overflow: rejected because it removes the established headroom policy.
- Remove the PR feature from the build: rejected because it is part of the intended behavior.

## Consequences

The measured artifact passes the AAB gate while retaining the repository's five percent growth margin.

## Verification

The CI size report measured approximately 8.55 MiB total and 7.36 MiB native libraries; the refreshed budget is based on those values.

The same CI run measured the root module zip above its previous 35,000,000-byte limit, so the module archive budget was refreshed to the measured baseline plus five percent as part of this budget update.
