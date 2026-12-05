# Agent Note: Procedural sky color validation

Status: implemented

## Problem

Procedural skies exposed top and shaping controls, but horizon and ground colors were rejected even though the renderer contract needs all three bands.

## Decision

Allow `horizon` and `ground` on procedural skies using the same color parsing and validation as gradient skies, while continuing to reject them for solid color, HDR, and physical kinds. Update field comments to describe procedural baking behavior.

## Alternatives considered

- Allowing the fields on every sky kind would hide authoring mistakes and conflict with kind-specific schema validation.
- Adding separate procedural-only color names would duplicate the established gradient contract.

## Consequences

Procedural sky scene files can now specify complete upper, horizon, and ground colors and round-trip through the existing YAML schema.
