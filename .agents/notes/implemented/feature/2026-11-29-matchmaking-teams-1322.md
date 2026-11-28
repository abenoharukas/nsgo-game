# Matchmaking teams and ticket expiry

Status: implemented

## Problem

Queued tickets had no expiry and matches returned a flat player list, so stale requests could be matched and team games had to split parties outside the matchmaker.

## Decision

Tickets may carry a deadline or receive one from `Matchmaker.TicketTTL`. `Expire` and `Match` use the injected clock. `Matchmaker.Teams` produces deterministic team splits while keeping every party together, ordered by party size, rating and ticket ID.

## Consequences

The default one-team behavior remains unchanged. Custom rules still return flat matchups, with team assignment applied when teams are configured.
