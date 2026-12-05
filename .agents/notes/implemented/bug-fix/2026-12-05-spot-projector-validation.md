# Agent Note: Restrict projector cookies to spot lights

Status: implemented

## Problem

The scene format accepted a projector cookie path on every light kind even though projector cookies are meaningful only for spot lights. This allowed documents that could not be interpreted consistently by renderers. The field came from the shadow settings work in #1387 ([2026-11-29-shadow-settings-1387](../architecture/2026-11-29-shadow-settings-1387.md)), which recorded it on every light kind; issue #3233 lists refusing it on point and directional lights as one of its acceptance items.

## Decision

Validation accepts `light.projector` only when `kind` is `spot`, while retaining the existing project-relative slash-separated path checks. A field error points at `projector` for directional and point lights, the same way `innerCone` and `outerCone` are refused on non-spot lights. The Go doc comment, the generated `scene.v4.json` schema and the English and Chinese docs state the same contract.

This is only the format-validation slice of #3233. `scenemodel.Renderer` still does not load or shade the cookie; that work stays open under #3233.

## Alternatives considered

- Accept the field on all light kinds and let renderers ignore it: this preserves permissive parsing but permits contradictory scene data and delays errors.
- Add a separate projector component: this would broaden the format for a constraint that belongs to light-kind validation.

## Consequences

Invalid projector assignments fail during parsing with a precise field path; existing spot-light documents remain unchanged. Version 4 documents that set `projector` on a directional or point light and used to load now fail, so the changelog records it as a change rather than a fix.
