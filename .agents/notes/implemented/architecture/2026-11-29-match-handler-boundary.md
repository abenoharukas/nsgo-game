# Agent Note: Match handler lifecycle boundary

Status: implemented

## Problem

Gameserver rooms already serialize membership, packet delivery, late-join snapshots and match ticks, but documentation did not distinguish those hooks from the proposed join approval, leave reasons, signals, termination and labels.

## Decision

Document the current room and match lifecycle as the stable boundary. A future handler API must queue external signals and callbacks onto the match tick, run join approval before seat allocation, and terminate before `OnStop` without changing existing packet and snapshot semantics.

## Alternatives considered

Letting external code mutate rooms directly would race the match goroutine. Adding ad-hoc messages for each lifecycle event would duplicate ordering and deadline behavior.

## Consequences

Current room behavior remains explicit and stable while the handler layer can be added through the existing mailbox direction. Search labels and structured reject reasons remain future extensions.

## Verification

Existing gameserver room and runner tests cover membership, snapshots, packet delivery and tick lifecycle. Changelog and note validation pass.
