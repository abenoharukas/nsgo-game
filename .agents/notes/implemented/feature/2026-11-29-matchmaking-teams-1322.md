# Agent Note: Deterministic matchmaking teams and ticket expiry

Status: implemented

## Problem

Queued tickets had no expiry and matches returned a flat player list, so stale requests could be matched and team games had to split parties outside the matchmaker.

## Decision

Tickets may carry a deadline or receive one from `Matchmaker.TicketTTL`. `Expire` and `Match` use the injected clock. `Matchmaker.Teams` produces deterministic team splits while keeping every party together, ordered by party size, rating and ticket ID.

## Alternatives considered

- **Keep expiry and team assignment in each game**: rejected because stale tickets and party splitting would diverge across server implementations.
- **Change the wire protocol**: rejected because teams are server-side matchmaking output and existing clients can consume the flat `Players` list.

## Consequences

The default one-team behavior remains unchanged. Custom rules still return flat matchups, with team assignment applied when teams are configured.

## Verification

`go tool nsgo check ./pkg/online/gameserver`, `go tool nsgo test ./pkg/online/gameserver`, and `bun run verify-notes`.
