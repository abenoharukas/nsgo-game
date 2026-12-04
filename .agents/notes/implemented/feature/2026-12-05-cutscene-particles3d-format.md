# Agent Note: Cutscene 3D particle clip format

Status: implemented

## Problem

Timeline control clips could only name 2D particle definitions, so a 3D-authored emitter path was rejected as an unknown field.

## Decision

Add `particles3d` as the third mutually exclusive content path on control clips. Its optional `offset` is a three-dimensional local-space value and is accepted only for this path.

## Consequences

The cutscene schema and parser can represent and validate authored 3D particle clips. Runtime emitter simulation and renderer integration remain follow-up work.

## Alternatives considered

Keeping 3D particle paths in a custom field would avoid changing the built-in schema, but would prevent strict validation and tooling from understanding the authored format.
