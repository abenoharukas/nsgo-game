# Agent Note: Agent spend accounting coverage

Status: implemented

## Decision

The existing editor usage record's input, cached-input, output-token, and estimated-cost counters are covered by a focused regression test. The persisted counters remain compatible with the current weekly request and spend-cap settings.

## Consequences

Cached input is accounted separately from uncached input when a provider reports both values. Full model-specific pricing and cache markers remain coordinated with #1747.
