# Agent Note: Generated asset hash and lineage

Status: implemented

## Problem

A picked generated asset's `.source.yaml` sidecar (`importsettings.AssetSource`) recorded the prompt, references, license and approver, but not which bytes were picked, which other arguments went to the generator, or which candidate a Vary this or Refine started from (#1946). Without a hash nothing can tell whether the file in the project is still the generated one, and without parameters and a parent a generated asset cannot be traced back through its variations.

## Decision

`AssetSource` gains four optional fields, written after `approvedBy` in this fixed order: `sha256` (lowercase hex of the picked bytes), `parameters` (a sorted string map of the generator arguments other than target, prompt and references: `count`, `kind`, and when sent `model`, `seed`, `vary_seed`, `refine`), `derivedFrom` (`{asset, sha256}`, a new `AssetSourceParent` type), and `referenceHashes` (SHA-256 keyed by the entry in `references`). Validation refuses a digest that is not 64 lowercase hex characters, a `derivedFrom` without `asset`, a multi-line parameter, and a reference hash for a path not listed in `references`; unknown fields stay refused, including inside `derivedFrom`.

The editor computes `parameters` from the exact argument map it sends and `referenceHashes` from the project files at generation time, on the background generation goroutine beside the reference decoding it already does, so Pick on the UI thread only hashes the in-memory candidate. A reference that does not resolve to a readable file inside the project (a missing file, a symlink out of the project) is skipped rather than failing the request. `VaryGeneratedCandidate` passes the varied candidate as `GenerateAssetParams.DerivedFrom`; `RefineGeneratedAsset` passes the picked candidate, else the selected one; `RegenerateAsset` passes none. The async UI paths do the same.

## Alternatives considered

### Bump `.source.yaml` to version 2 now

Strongest argument: #1946 proposes version 2 with `references` turned into `{path, sha256}` pairs. Rejected for this change: #1748 already added `kind` and `files` as optional version 1 fields, and every new field here is optional too, so version 1 sidecars stay valid without a migration; `referenceHashes` beside the existing `references` list keeps old files byte-identical on a round trip. The version bump can come with the `game check` and `game credits` reporting that still remains in #1946.

### Record only `kind` and `count` as parameters

Strongest argument: a small, stable set. Rejected: `seed`, `vary_seed`, `refine` and `model` are what reproduce a candidate, and taking the map the editor actually sends keeps the record from drifting from the call.

## Consequences

New picks carry enough to detect edits after generation and to follow lineage one step back; sidecars written before this change have no hash until picked again. Still open in #1946: the version 2 bump, `requestId` (#1939), and `credits.ScanGeneratedLicenses` computes the current asset hash when a sidecar has `sha256`; `credits.Collect` carries `EditedAfterGeneration` into credits entries and `credits.Markdown` writes a deterministic integrity section, so `game credits` exposes assets edited after generation. A missing asset is treated as edited. `game check` and release gates still do not fail on this advisory state.

Verification covers matching and edited bytes in `pkg/tooling/credits/source_licenses_test.go` and deterministic reporting in `pkg/tooling/credits/credits_test.go`.
