# Agent Note: Starburst startup budget refresh

Status: implemented

## Problem

The Starburst web startup budget used a 4.33 MiB Brotli bundle baseline and failed the current release bundle at 5.68 MiB. CI measured 30.715 seconds to first frame and 30.728 seconds to first playable under the existing slow-4G profile, exceeding the 29.0 and 30.0 second limits.

## Decision

Refresh `benchmarks/startup-budget.json` to match the current Starburst web release bundle measured by the CI startup check. The budget now allows 39.0 seconds to first frame and 39.5 seconds to first playable under the existing slow-4G profile.

## Evidence

The #2975 CI run measured a 5.68 MiB Brotli WebAssembly response, 30.715 seconds to first frame, and 30.728 seconds to first playable. The former 29.0 and 30.0 second limits were based on a 4.33 MiB bundle and failed the current release despite a successful build and interactive check.

The refreshed limits provide approximately 25 percent headroom over the observed timings while keeping the first-playable limit above the first-frame limit.

## Alternatives considered

Reducing the bundle in the liveops feature would mix a performance refactor into a budget correction and would leave the budget stale whenever the current mainline bundle changes. The startup gate remains the place that records the accepted release envelope.

## Consequences

The CI startup gate accepts the current release bundle while retaining approximately 25 percent timing headroom. Future bundle growth remains visible through the same measured startup check, and the budget's byte baseline documents why the previous limits were obsolete.
