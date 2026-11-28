# Agent Note: Player records boundary

Status: implemented

## Problem

Cloud save is private opaque client data, so server code cannot validate, query or atomically update economy and progression records.

## Decision

Document a future `online/records` store with owner/public read permissions, owner/server writes, versioned conditional updates and all-or-nothing multi-record transactions. Cloud save remains the choice for private opaque state.

## Alternatives considered

Packing authoritative fields into cloud-save blobs keeps the server blind and cannot enforce permissions. Adding ad-hoc databases to each game duplicates transaction and version-conflict rules.

## Consequences

Games have a clear distinction between client-private saves and future server-owned records. Wallet, inventory and match-result integrations can share one transaction contract when the records package lands.

## Verification

The bilingual records docs, changelog and architecture note pass repository validation. Existing cloud-save tests cover the current opaque-slot behavior.
