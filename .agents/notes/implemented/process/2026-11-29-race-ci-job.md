# Agent Note: Race detector CI job

Status: implemented

## Problem

The default test workflow did not run the root module under Go's race detector, leaving concurrent editor and runtime regressions to manual diagnosis.

## Decision

The test workflow adds a Linux Depot job that runs `go tool nsgo test ./... -- -race` with a longer timeout, while the existing platform and template jobs remain unchanged.

## Alternatives considered

Replacing the normal tests with race tests would make every platform job slower and would not cover the existing macOS matrix. A GitHub-hosted runner would violate the repository's Depot runner policy.

## Consequences

Race failures become required pull-request feedback for the root module. Tools, templates, and platform-specific jobs remain covered by their existing workflows.
