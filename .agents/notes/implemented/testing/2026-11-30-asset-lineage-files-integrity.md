# Agent Note: Asset lineage multi-file integrity

Status: implemented

## Problem

Generated asset source sidecars support a `files` list for multi-file outputs, hashes and parent lineage. Validation checked each path but allowed the same covered file to appear twice, making the provenance set ambiguous and allowing non-canonical duplicate entries.

## Decision

Reject duplicate `files` entries during `ValidateAssetSource`, before encoding or writing a sidecar. Keep ordering unchanged because it is the deterministic output order supplied by the generator, and retain the existing hash and parent checks.

## Alternatives considered

Silently deduplicating would alter author input and could hide a generator bug. Sorting the list would change the generator's declared output order and is unnecessary for detecting duplicates.

## Consequences

Multi-file lineage records now represent a set of unique project-relative outputs, and malformed sidecars fail with a field-specific error. Existing single-file and ordered multi-file sidecars remain byte-for-byte stable.

## Verification

`go tool nsgo test ./pkg/importsettings -- -run TestAssetSourceRejectsDuplicateCoveredFiles` and `go tool nsgo check ./pkg/importsettings` pass.
