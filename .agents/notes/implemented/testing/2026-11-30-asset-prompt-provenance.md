# Agent Note: Asset prompt and reference provenance

Status: implemented

## Problem

Asset generation records the person's prompt, the composed prompt sent to the untrusted generator, and hashes of readable references. The suite checked those fields immediately after a pick, but did not prove that a reference hash remains tied to the request-time bytes when the project file changes before the candidate is accepted.

## Decision

Extend the lineage test to mutate a referenced file between generation and Pick and require the sidecar's `referenceHashes` to retain the original digest. Keep the existing prompt-authority and single-composition test, which protects against a generator rewriting the prompt or stacking style text across Vary, Refine and Regenerate calls.

## Alternatives considered

Rehashing references at Pick would make provenance depend on a later working tree state and could misdescribe what the generator saw. Storing only the current file hash would lose evidence of the request input.

## Consequences

Reference provenance now has an explicit regression for the request-to-pick interval, while normal generation and prompt composition behavior remain unchanged.

## Verification

`go tool nsgo test ./pkg/editor -- -run TestAssetGeneratorPickRecordsHashParametersAndLineage` and `go tool nsgo check ./pkg/editor` pass.
