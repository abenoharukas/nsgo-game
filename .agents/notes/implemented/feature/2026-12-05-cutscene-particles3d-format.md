# Cutscene 3D particle clip format

## Decision

Add `particles3d` as the third mutually exclusive content path on control clips. Its optional `offset` is a three-dimensional local-space value and is accepted only for this path.

## Consequences

The cutscene schema and parser can represent and validate authored 3D particle clips. Runtime emitter simulation and renderer integration remain follow-up work.
