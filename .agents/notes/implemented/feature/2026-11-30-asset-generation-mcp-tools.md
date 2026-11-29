# Agent Note: Agent asset-generation MCP tools

Status: implemented

## Problem

Generated Assets could be driven only by editor UI methods. An agent could not request image or sound candidates, inspect candidate IDs, or ask for variations while preserving the person-only Pick boundary.

## Decision

The editor MCP server exposes `asset_generate`, `asset_candidates`, and `asset_vary`. The tools call existing editor generation methods, return candidate IDs and recommendation-only text, and do not expose Pick. Their actions use the existing MCP permission path. Existing unsupported generator kinds remain refused by the editor's in-memory validator.

## Alternatives considered

Adding an agent Pick tool would make a paid or authored-project write happen without the person reviewing the candidate. Reimplementing generator calls in editormcp would duplicate validation and provenance behavior. Both are rejected in favor of routing through Editor.GenerateAsset and keeping Pick out of the MCP surface.

## Consequences

Agents can request and compare image and sound candidates through the same generator sessions as the UI. Texture, model, animation, and tileset generation still require their validators and multi-file Pick work under the broader issue.
