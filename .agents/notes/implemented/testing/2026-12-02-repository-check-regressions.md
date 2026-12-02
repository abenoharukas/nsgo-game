# Agent Note: Keep repository checks aligned with the module

Status: implemented

## Problem

The repository checks drifted after packages and project fields were added. The skill package catalog omitted five importable packages, the scene merge field count and release-project key expectation were stale, and Windows dependency checks treated `net` brought by NSGo core as an assets dependency.

## Decision

Update the package catalog and test expectations from the current package and project contracts. The native asset checks compare dependencies added by `pkg/assets` with the dependencies already required by `github.com/nsgo-dev/nsgo/core`, while continuing to reject `net/http` and `crypto/tls` and all forbidden dependencies on targets where core does not bring them in.

## Alternatives considered

Removing the checks would hide real dependency regressions. Hard-coding the Windows `net` exception would become stale when NSGo core changes, so the tests derive the baseline from the core package for each target.

## Consequences

Repository checks remain strict for new asset networking dependencies, and package and project metadata failures identify the current source contract instead of requiring manual synchronization after every merge.

## Verification

The focused `go tool nsgo test` and `go tool nsgo check` commands for `internal/repocheck`, `pkg/assets`, `pkg/sceneformat`, and `internal/gamecli` pass, together with changelog and note validation.
