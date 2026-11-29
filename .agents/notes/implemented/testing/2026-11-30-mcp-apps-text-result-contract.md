# Agent Note: MCP Apps text-result compatibility contract

Status: implemented

## Problem

MCP Apps metadata is intentionally attached only to successful playtest and viewport results. The negotiation tests covered widget resources and viewport metadata, but did not protect ordinary text tools from accidentally receiving widget metadata or changed text when a client declares the UI extension.

## Decision

Extend the capability-gated server test to call `skill_get` with an MCP Apps client and require the normal section text, no tool error, and no `ui.resourceUri` metadata. This keeps the result contract explicit without adding production branching.

## Alternatives considered

Comparing serialized results from two independent sessions would be brittle because session state and resource IDs differ. Testing a non-widget tool within the negotiated session isolates the compatibility requirement while retaining the existing resource and widget checks.

## Consequences

Future changes to `withMCPAppsWidget` or capability middleware must preserve normal text tool responses for widget-capable clients. Widget clients continue to receive per-result metadata only on the three supported visual tools.

## Verification

`go tool nsgo test ./pkg/editor/editormcp -- -run TestMCPAppsWidgetsAreNegotiatedAndGated` passes.
