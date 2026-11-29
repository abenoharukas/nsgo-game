# Agent Note: identify MCP Apps widget results

Status: implemented

## Problem

The MCP Apps negotiation exposed one static widget URI for every playtest and viewport result. A host could not distinguish which result a widget represented, and the server handler did not attach widget metadata to tool results.

## Decision

The editor server gates widget resources for MCP Apps clients and decorates successful supported tool results with a unique query-bearing URI containing a monotonically increasing session identifier and tool name. The base URI remains the listed resource, and the resource reader echoes the requested URI so hosts can bind the rendered widget to the result that produced it.

## Alternatives considered

- Keep one static URI per widget type. This is simpler but allows hosts to reuse a stale widget for a later result.
- Encode the full report or image in the URI. This would expose result data in resource identifiers and exceed the resource contract; the result content remains the transport for that data.

## Consequences

MCP Apps hosts can associate each successful playtest or viewport result with a distinct resource URI, while unsupported clients and error results retain their existing metadata and content. The server adds one process-local atomic counter and keeps resource capability negotiation unchanged.
