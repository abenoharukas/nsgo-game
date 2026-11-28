# Agent Note: Runnable examples coverage

Status: implemented

## Problem

The repository has complete game examples and a nine-chapter tutorial, but package documentation did not clearly explain which projects provide visual integration coverage versus API-only examples.

## Decision

Keep full game projects under `examples/` and focused progression under `examples/tutorial`, and state that split from both language indexes. Package pages remain the API contract while runnable projects demonstrate integration.

## Alternatives considered

Adding a separate one-file sample for every package immediately would duplicate project setup and increase build maintenance before the existing examples are cataloged. A generated package-to-example inventory can follow once feature examples are added.

## Consequences

Newcomers and agents have a documented path from API reference to runnable integration. The current examples remain unchanged and continue to serve as build/test fixtures.

## Verification

The bilingual index entries are deterministic documentation changes. Changelog and note validation pass.
