# Agent Note: Agent spend accounting coverage

Status: implemented

## Problem

The editor's usage record needed a regression covering cached-input, output-token, and estimated-cost counters alongside ordinary input accounting.

## Decision

The existing editor usage record's input, cached-input, output-token, and estimated-cost counters are covered by a focused regression test. The persisted counters remain compatible with the current weekly request and spend-cap settings.

## Consequences

Cached input is accounted separately from uncached input when a provider reports both values. Full model-specific pricing and cache markers remain coordinated with #1747.

## Alternatives considered

Keeping only aggregate input and output assertions would miss cache-specific accounting regressions. The focused record test preserves the existing pricing implementation while covering each persisted counter.
