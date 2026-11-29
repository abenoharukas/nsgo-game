# Agent Note: Report reusable scene parameters

Status: implemented

## Problem

The structured `scene_read` response omitted reusable scene parameter declarations even though the editor already parsed them.

## Decision

The editor MCP `scene_read` structured result now includes the open scene's typed parameter declarations, preserving the existing YAML text and object-origin report. Instance mutation and parameter promotion remain follow-up editor commands.

## Alternatives considered

Adding a separate MCP tool would require clients to read the same scene twice. Including typed declarations in the existing structured response keeps the read contract coherent.

## Consequences

Agents can discover reusable parameters in one read. Mutation and promotion still require the existing editor commands.
