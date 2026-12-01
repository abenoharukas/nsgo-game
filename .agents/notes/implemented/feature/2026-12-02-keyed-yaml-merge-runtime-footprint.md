# Agent Note: Keep keyed YAML merge tooling out of runtime packages

Status: implemented

## Problem

Authoring tools need keyed YAML merge support, but importing the merge engine from every resource format package makes minimal game targets link the complete YAML merge implementation. That dependency growth pushes WebAssembly and Android native binaries beyond their existing size budgets.

## Decision

Keep format registration in `internal/yamlmerge/formats`, imported by the merge CLI and editor. Runtime packages expose their existing parse and encode functions without importing the merge engine solely for an `init` registration. This keeps the registration set available to authoring tools while preserving the runtime dependency boundary.

## Alternatives considered

- Increase size budgets: rejected because it hides a tool dependency in shipped binaries and makes every target larger.
- Add build tags for individual registrations: rejected because it duplicates platform rules and leaves the dependency boundary unclear.

## Consequences

Minimal game targets avoid linking the keyed merge engine, returning the sizeprobe WebAssembly and Android native builds to the existing budget range. The merge CLI and editor own registration and must continue importing the tool-side format package; runtime packages do not self-register with the merge engine.

## Verification

The sizeprobe WebAssembly build returns to the existing budget range, and the internal YAML merge and game CLI merge tests pass.
