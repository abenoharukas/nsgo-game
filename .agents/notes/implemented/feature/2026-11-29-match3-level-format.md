# Agent Note: Match-3 level format

Status: implemented

## Problem

The proposed match-3 template needs authored level dimensions, move limits, goals, and initial cells with strict validation.

## Decision

`match3.Level` parses version-one YAML, refuses unknown/trailing fields, and validates dimensions, goals, moves, and exact cell count.

## Alternatives considered

Keeping level data in template code prevents editor and tooling reuse. A free-form cell list without dimension validation allows malformed boards to reach the solver.

## Consequences

The future match-3 template can load levels independently from board mechanics and save progress against stable dimensions.
