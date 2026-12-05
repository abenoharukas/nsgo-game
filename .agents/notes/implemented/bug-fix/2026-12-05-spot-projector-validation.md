# Agent Note: Restrict projector cookies to spot lights

Status: implemented

## Problem

The scene format accepted a projector cookie path on every light kind even though projector cookies are meaningful only for spot lights. This allowed documents that could not be interpreted consistently by renderers.

## Decision

Validation accepts `light.projector` only when `kind` is `spot`, while retaining the existing project-relative slash-separated path checks. A field error points at `projector` for directional and point lights. Documentation states the same contract in English and Chinese.

## Alternatives considered

- Accept the field on all light kinds and let renderers ignore it: this preserves permissive parsing but permits contradictory scene data and delays errors.
- Add a separate projector component: this would broaden the format for a constraint that belongs to light-kind validation.

## Consequences

Invalid projector assignments fail during parsing with a precise field path; existing spot-light documents remain unchanged.
