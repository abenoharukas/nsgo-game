# Agent Note: Gameplay visual log MCP readout

Status: implemented

## Problem

`pkg/tooling/gamedebug` already records bounded per-step messages, category snapshots and shapes, but a remote editor or agent could not query those records while inspecting a running game.

## Decision

Add the optional `mcp.Config.VLog` and `VLogFunc` providers and register `game_vlog_read`. The tool reuses `VLog.Entries` and `VLog.Shapes`, filtering by entity, category and inclusive fixed-step range. A reversed range is rejected, and an unconfigured bridge returns an explicit `configured: false` result. The existing release stub remains unchanged, so release builds keep the visual log compiled out.

## Alternatives considered

Adding a second ring buffer in MCP would duplicate retention and JSON format logic. Making MCP mutate or scrub the game loop would violate the read-only debugger boundary. Persisting files from the bridge would add lifecycle and path policy that the existing `WriteJSONL` API already leaves to the game.

## Consequences

Editor and remote agents can request exactly the records for a selected entity and timeline interval without changing runtime state. Shape rendering and timeline UI can consume the same result later, while games that do not configure a visual log pay only for the registered read tool.

## Verification

`go tool nsgo test ./pkg/mcp -- -run TestVLogRead` and `go tool nsgo check ./pkg/mcp` pass.
