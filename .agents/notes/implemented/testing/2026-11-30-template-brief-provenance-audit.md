# Agent Note: Template brief provenance audit

Status: implemented

## Problem

Template brief support validated canonical YAML and matching playtest bounds, but a template could silently change the meaning of its statements by marking the brief or a referenced target `locked` or `assumption`. That would undermine the editor and agent guidance around which values may change, while reports correctly retained `pending` for unmeasured targets.

## Decision

Extend the existing all-template test to require `assumption` on each template's root brief, `target` on every feel target, and `target` on every `playtest.yaml` goal sourced from the brief. Keep the existing target lookup and bound comparison, and document the three-state contract in both template guides.

## Alternatives considered

Adding runtime normalization would hide authoring mistakes and alter user-authored provenance. Checking only the generated embedded fixtures would miss drift in source template modules, so the existing registry-wide test remains the enforcement point.

## Consequences

Template provenance changes now fail close to the fixture that introduced them. `pending` remains a report status for targets without a measured metric and does not get confused with provenance.

## Verification

`go tool nsgo test ./internal/gamecli -- -run TestTemplatesShipBriefsAndResolveBriefPlaytestGoals -count=1` passes.
