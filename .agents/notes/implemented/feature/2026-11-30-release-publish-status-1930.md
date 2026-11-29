# Agent Note: Publish status MCP readout

Status: implemented

## Problem

Agents could not read the editor's recorded publish state without invoking a mutating release action.

## Decision

The editor MCP server exposes `release_publish_status` as a read-only tool over `PublishRecord.Status`. It accepts one validated destination and never performs uploads or confirmations.

## Alternatives considered

Exposing the full publish record would leak unrelated details and credentials. A validated destination-specific status readout keeps the MCP surface narrow.

## Consequences

Agents can report the same ordered publish status used by the editor without receiving credentials or bypassing person-only confirmation. Store-console go-live facts remain locally recorded confirmations.
