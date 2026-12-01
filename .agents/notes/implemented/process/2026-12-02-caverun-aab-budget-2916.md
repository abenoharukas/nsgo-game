# Agent Note: Compliance AAB budget refresh

Status: implemented

## Problem

The compliance feature increases the current Cave Run Android artifact beyond the historical AAB budget. The old archive and native-library limits were measured before real-name and anti-addiction support was present.

## Decision

Refresh the shared Cave Run Android AAB budget from the current compliance baseline and retain the repository's five-percent headroom policy. The total archive limit is 9,412,778 bytes and the per-ABI/native-libs limit is 8,101,533 bytes.

## Alternatives considered

- Remove compliance functionality to fit the historical budget: rejected because the feature is required.
- Add a pull-request-only exception: rejected because the budget must represent the supported base artifact consistently.

## Consequences

The AAB check accepts the current compliance artifact while preserving five-percent growth headroom. Future size regressions remain visible above the refreshed limits.
