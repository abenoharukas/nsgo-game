# Agent Note: Built-in agent provider formats

Status: implemented

## Problem

Editor settings already persisted a provider format, endpoint, and two model IDs, but the runtime accepted only Anthropic Messages requests. Selecting `openai` therefore failed before contacting a configured local or gateway endpoint.

## Decision

Keep Anthropic as the existing default and add an OpenAI-compatible Chat Completions adapter beside it. The adapter converts the editor's internal history into OpenAI messages, maps function tools and tool results, and resolves a `/v1` base endpoint to `/v1/chat/completions`. API keys use `Authorization: Bearer` for OpenAI requests.

## Alternatives considered

- Sending Anthropic payloads to OpenAI endpoints would lose tool-call semantics and fail against compatible servers.
- Replacing the shared history representation would expand the change across editor state and persistence without improving the wire adapter.

## Consequences

The editor can connect to OpenAI-compatible gateways and local loopback servers while preserving the existing Anthropic path and bounded conversation history. The adapter currently handles the Chat Completions wire format and function tools used by the editor.

## Verification

Focused built-in provider and runtime tests cover settings round trips, endpoint/model selection, tool calls, bearer authentication, and the OpenAI endpoint path.
