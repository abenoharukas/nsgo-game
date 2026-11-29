# Agent Note: Isolate editor MCP fixtures from local agent CLIs

Status: implemented

## Problem

Connecting an MCP client puts the fixture editor in local-agent mode. A review action such as Keep all can therefore start a default automation and invoke the developer's configured CLI while an editormcp test is running. That made the proposed-deletion regression race with an unrelated process and fail intermittently under repeated runs.

## Decision

The shared editormcp editor fixture installs a deterministic no-op `AgentRunner` that emits completion and returns success. Tests that exercise an agent runner explicitly replace this field. Fixture projects continue to write an empty `automations.yaml`, while the runner override covers the local-agent mode enabled by the MCP connection.

## Alternatives considered

- Relying on an empty `automations.yaml` alone leaves the editor's local-agent fallback available after an MCP connection, so it does not isolate Keep all from a real CLI.
- Disabling MCP initialization would remove the behavior under test and would not exercise the proposed-deletion path through the server.

## Consequences

Repeated editormcp tests cannot start a machine-local agent process or consume its credentials. Tests requiring agent execution remain explicit and deterministic because they install their own `AgentRunner`.
