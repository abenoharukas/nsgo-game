# Agent Note: Assets plan proposal fields

Status: implemented

## Problem

The initial assets plan codec could group approved batches but could not preserve the proposal state needed before editor job submission.

## Decision

Items now optionally record lifecycle status, generator, retry and reuse counts, and a fallback reason. Status and counts are strictly validated and encoded deterministically.

## Consequences

The file can carry planning metadata ahead of editor approvals. Submission, approval UI, Pick updates, and retry enforcement remain coordinated with #1939 and #1748.

## Alternatives considered

Keeping proposal metadata outside the plan file would prevent deterministic review and round trips. Encoding it in the existing versioned item format keeps planning state with the asset declaration.
