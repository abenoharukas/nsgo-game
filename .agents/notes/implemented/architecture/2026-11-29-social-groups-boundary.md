# Agent Note: Social groups boundary

Status: implemented

## Problem

The backend has session-scoped rooms and matchmaking parties but no persistent group model for clans, roles, approval joins, bans or searchable membership.

## Decision

Document persistent groups as a future `online/social` service backed by account stores. Its role model must enforce owner/admin/member permissions transactionally, keep the last owner from leaving, and separate requests and bans from member limits.

## Alternatives considered

Storing groups inside a gameserver room would lose them when the room closes and cannot support search before a match. Adding ad-hoc role checks to account callers would scatter privilege rules across services.

## Consequences

Current room and matchmaking APIs remain session-scoped and stable. A future social implementation has a clear schema and permission boundary for memory, SQLite and Postgres stores plus HTTP routes.

## Verification

The bilingual social docs, changelog and note validation pass. Existing room/matchmaking tests cover the current session-scoped behavior.
