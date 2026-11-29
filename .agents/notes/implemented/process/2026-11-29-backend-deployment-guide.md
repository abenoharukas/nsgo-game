# Agent Note: Backend deployment guidance

Status: implemented

## Problem

Service pages described SQLite and Postgres separately but did not tell operators which store fits production, how to back up SQLite WAL files, or how to deploy the three daemons behind TLS and rate limits.

## Decision

Add equivalent English and Chinese deployment pages. Production uses Postgres with explicit DSNs, edge TLS/rate limiting, shared key material and health checks. SQLite is limited to development or one durable node, and memory stores are test-only.

## Alternatives considered

Leaving store choice to each service page makes the unsafe single-container SQLite path easiest to copy. Requiring a full orchestrator guide would be too deployment-specific for the game layer.

## Consequences

Operators get a clear production baseline and restore expectations while retaining a simple SQLite path for development. Service-specific infrastructure remains configurable outside the repository.

## Verification

The bilingual backend deployment pages, changelog and process note are checked with the repository documentation workflow.
