# Agent Note: Editor project asset creation helpers

Status: implemented

## Problem

The editor could create rigs and GridMaps in memory, but callers had to hand-write project paths and save them separately.

## Decision

`Editor.NewRigProjectFile` and `Editor.NewGridMapProjectFile` validate authored extensions, create the canonical in-memory asset, and save it beneath the open project root.

## Alternatives considered

Adding UI command wiring first would duplicate path validation and leave MCP and headless callers without the same contract. Requiring callers to invoke creation and saving separately preserves the original gap.

## Consequences

File-menu and MCP commands can call one project-aware helper. Tileset creation and visible command registration remain follow-up work.
