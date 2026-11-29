# Agent Note: Social party boundary

Status: implemented

## Problem

Matchmaking tickets can carry party member IDs, but the repository has no shared party lifecycle for leaders, invites, join requests, disconnect handover or queue cancellation.

## Decision

Document `Ticket.Party` as the current matchmaker boundary. Persistent party state and realtime social operations belong in a future `online/social` service over the socket layer, then queue one ticket containing all members.

## Alternatives considered

Embedding party state in a gameserver room would lose it when the room closes and cannot support parties before server selection. Letting each game hand-roll leader and invite state duplicates lifecycle races.

## Consequences

Current matchmaking behavior stays explicit while a future social service can add cross-process routing and party lifecycle without changing ticket shape.

## Verification

The bilingual social and gameserver docs, changelog and note validation pass. Existing matchmaking tests cover party member lists in tickets.
