# Agent Note: Strict benchmark coverage

Status: implemented

## Problem

The benchmark gate evaluated only names already listed in `benchmarks/baseline.yaml`. New benchmarks could run in CI without any regression budget until a maintainer manually added them.

## Decision

`bench.EvaluateStrict` marks every measured benchmark absent from the baseline as a failure, while the existing `Evaluate` behavior remains available for callers that intentionally allow unbaselined measurements. `game bench -strict` selects the strict evaluator and reports missing names as `[FAIL]` entries.

## Alternatives considered

- Automatically append every new benchmark to the baseline during a check. Rejected because a regression could become accepted without review.
- Make strict coverage the default immediately. Rejected because existing projects rely on exploratory benchmarks that are intentionally outside the tracked baseline.

## Consequences

CI can require new benchmarks to add an explicit baseline entry in the same change. Exploratory runs keep the previous warning-only behavior unless `-strict` is passed. The baseline YAML format remains unchanged in this slice.
