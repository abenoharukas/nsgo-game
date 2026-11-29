# Agent Note: Publish status MCP readout

Status: implemented

## Decision

The editor MCP server exposes `release_publish_status` as a read-only tool over `PublishRecord.Status`. It accepts one validated destination and never performs uploads or confirmations.

## Consequences

Agents can report the same ordered publish status used by the editor without receiving credentials or bypassing person-only confirmation. Store-console go-live facts remain locally recorded confirmations.
