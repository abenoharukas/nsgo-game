# Agent Note: editor object capabilities

Status: implemented

## Problem

Editor clients could discover an object's origin but not whether a requested structural edit was currently allowed or why it was refused.

## Decision

`selection_get` and `scene_read` now expose the actions available for each resolved scene object before a write. The shared `Editor.ObjectEditability` helper drives the inspector and context-menu read-only state for play mode, pending sketch confirmation, object locks, and agent touches. The MCP layer adds task holds and the `scene_edit` permission evaluation, returning a reason for each disabled action and the holding task title when available.

Object origin and override routing remain in the existing `edit` block. Foreign instanced and inherited objects report their source and override location while structural edits are disabled because the current scene-edit operations only mutate local objects.

The response is additive JSON. Existing clients can ignore `editable`, while agents can read it before calling a mutating tool.

## Alternatives considered

Having each MCP tool recompute permissions would duplicate editor rules and could disagree with the inspector. A shared capability result keeps the read-only UI and MCP responses aligned.

## Consequences

Clients can avoid rejected writes by reading capabilities first. Capability reasons become part of the additive JSON response and must remain stable enough for agents to act on.
