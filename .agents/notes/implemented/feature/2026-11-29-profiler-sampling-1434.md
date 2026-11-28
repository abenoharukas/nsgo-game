# Agent Note: Runtime CPU and heap profiling

Status: implemented

## Problem

The profiler could show only marked zones and allocation totals, without Go runtime function and heap sampling.

## Decision

Expose thin debug helpers around `runtime/pprof` for CPU start/stop and heap snapshots, with a mutex guarding profile lifecycle.

## Alternatives considered

- Building a custom sampler would duplicate runtime profiling and produce incompatible output.
- Starting profiles implicitly every frame would impose overhead and surprise release builds.

## Consequences

Editor and MCP layers can request standard pprof artifacts. Profile summaries, path policy and release no-op stubs remain follow-up work.
