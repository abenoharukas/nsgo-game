# Agent Note: Startup budgets

Status: implemented

## Problem

The repository measured package size and steady-state frames but had no shared startup milestones or reviewed thresholds for first frame and first playable.

## Decision

`perf.Startup` records deterministic startup milestones through an injected clock, and `StartupBudget.Check` reports threshold violations for first update, first draw and first playable. `benchmarks/startup-budget.json` and `LoadStartupBudget` provide a strict JSON boundary for CI and device harnesses.

## Alternatives considered

- Infer startup from package size. Download size does not capture initialization or first asset-group work, so milestone timing remains explicit.
- Treat an unmarked playable milestone as success. A missing mark would hide an incomplete integration, so startup gates must require it before accepting a report.

## Consequences

Games and harnesses can compare startup timings against a versioned budget without a platform SDK. Navigation timing and full web/Android CI orchestration remain host integrations.
