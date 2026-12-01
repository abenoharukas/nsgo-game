# Agent Note: Format cutscene tests and refresh CI budgets for PR 2917

Status: implemented

## Problem

The cutscene timeline PR had two unformatted Go tests and inherited stale package/archive budgets from before the current repository baseline.

## Decision

Run gofmt on the reported tests and refresh the Cave Run AAB and root module zip budgets using the validated five percent headroom baselines.

## Alternatives considered

- Ignore formatting because behavior is unchanged: rejected because CI treats gofmt as a required gate.
- Raise limits only by the observed overflow: rejected because it removes established headroom.

## Consequences

The PR remains behaviorally unchanged while its required formatting and artifact budget checks use current baselines.

## Verification

The modified files are formatted; budget and notes checks are included in the replacement CI run.
