# Agent Note: Inventory catalog JSON Schema

Status: implemented

## Problem

Item catalogs were validated only by Go at load time. Editors and CI had no schema to complete or validate the version and item fields before a game started.

## Decision

`inventory.Schema` emits a draft-07 schema from the existing `ItemDef` YAML tags, requires the current version, and rejects unknown top-level fields. It reuses the repository JSON Schema reflector and preserves the catalog loader as the runtime authority.

## Alternatives considered

### Hand-write a JSON Schema file

A checked-in file would drift whenever ItemDef changes. Generating from the same tagged type keeps field names aligned with Encode and Parse.

### Make the loader depend on JSON Schema validation

Runtime parsing already provides detailed domain validation such as duplicate IDs and finite stats. The schema serves editor and CI tooling without replacing those checks.

## Consequences

Tools can validate and complete inventory catalogs before loading them. The schema covers the inventory format as a core slice of #1510, while schemas for other authored formats remain separate follow-up work.
