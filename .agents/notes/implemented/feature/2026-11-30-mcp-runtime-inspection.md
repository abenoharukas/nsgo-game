# Agent Note: runtime MCP inspection providers

Status: implemented

## Problem

The MCP bridge had provider contracts for 3D and UI inspection but did not expose them as tools to agents.

## Decision

The existing `mcp3d.Provider` and `mcpui.Provider` contracts now have MCP tool registration in the parent bridge. `Config.ThreeD` adds node listing, node inspection, camera and raycast tools. `Config.UI` adds a widget tree read and activation tool. The parent package owns JSON schemas and automation registration, while the optional provider packages remain independent from renderer, physics and game UI implementations.

The tools return provider snapshots directly and resolve UI targets through `mcpui.Activate`, preserving path-first and unique-label lookup, disabled-widget refusal, and provider-owned handlers. No renderer or physics imports were added to `pkg/mcp` beyond the existing provider contracts.

## Alternatives considered

Adding renderer and UI dependencies to the bridge would make the MCP package difficult to reuse headlessly. Registering tools through existing provider interfaces preserves package boundaries.

## Consequences

Agents can inspect runtime state through one bridge while providers retain ownership of snapshots and handlers. Provider implementations must continue to satisfy the documented contracts.
