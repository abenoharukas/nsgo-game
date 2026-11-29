# Agent Note: RPG database YAML

Status: implemented

## Problem

RPG templates had separate records for classes, actors, skills, enemies and troops, leaving no shared data model or cross-reference validation. The initial shared format also lacked field-located diagnostics for malformed records and did not expose the combat stats or record lookups that template code needs.

## Decision

`pkg/rpgdata` defines one versioned YAML database with strict decoding, deterministic encoding, ID and reference validation, and a small `Progression` value for experience and level-up events. Enemy records carry non-negative attack and defense values. `Database.Class` and `Database.Enemy` return records by ID for callers joining the database to runtime data. Parsing and validation return `*loaderr.Error` values with the offending field and repair guidance, and validation rejects undefined learned skills, skills above a class's level cap, empty stat curves and empty troops.

## Alternatives considered

Keeping records in each template avoids a new package but repeats schema and validation. Reusing runtime inventory and ability types directly would couple the file format to unrelated runtime APIs, so the database stays engine-agnostic. Returning plain errors would preserve the old implementation's small surface, but callers could not locate or repair invalid YAML consistently with the other versioned formats.

## Consequences

Templates can adopt common RPG records incrementally and can resolve class and enemy records without duplicating searches. Editors and tools can point at the exact field that needs repair when a database is invalid. The package remains independent of battle execution and editor integration, which remain follow-up work.
