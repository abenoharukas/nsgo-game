# Agent Note: Add stretch track format

Status: implemented

## Problem

Timeline files could not express an object that follows a moving goal while preserving a chosen volume. Authors had to key rotation and scale manually.

## Decision

Reserve a built-in `stretch` track with an `object`, axis and volume policy. Clips name exactly one target object or world point and may set a finite bulge exponent. Parser validation rejects unsupported fields and invalid axis, volume, goal and rest-length values.

## Alternatives considered

- A custom track would keep the core format unchanged but would prevent portable cutscene validation and shared tooling.

## Consequences

The schema and docs can describe stretch constraints deterministically. Runtime pose evaluation remains a follow-up and will consume these validated fields.
