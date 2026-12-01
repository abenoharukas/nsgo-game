# Keyed YAML merge registration boundary

## Decision

Keep format registration in `internal/yamlmerge/formats`, imported by the merge CLI and editor. Runtime packages expose their existing parse and encode functions but do not import the merge engine solely for an `init` registration.

## Why

The keyed merge implementation is needed by authoring tools. Importing it from every format package made minimal game targets link the complete YAML merge engine, increasing the WebAssembly and Android native binaries beyond their budgets. A tool-owned registration package preserves the same registration set while keeping runtime dependency graphs small.

## Rejected

Adding more budget headroom would hide a tool dependency in shipped game binaries and make every target larger. Build tags on individual registrations would duplicate platform rules and leave the dependency boundary unclear.

## Verification

The sizeprobe WebAssembly build returns to the existing budget range, and the internal YAML merge and game CLI merge tests pass.
