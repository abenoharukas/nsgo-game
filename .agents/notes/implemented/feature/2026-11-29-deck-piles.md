# Agent Note: Deterministic deck piles

Status: implemented

## Problem

Deckbuilders repeatedly implement draw reshuffles and end-turn keyword handling, with edge cases around retained and ethereal cards.

## Decision

`pkg/cards/deck` owns deterministic draw, hand, discard, and exhaust piles backed by `random.Stream`. Drawing reshuffles discard, while end turn retains marked cards and exhausts ethereal cards.

## Alternatives considered

Keeping pile rules in each template duplicates reshuffle bugs. Using the global random source would make seeded runs and replays diverge.

## Consequences

Future card-set YAML and snapshot APIs can build on this pile core. Effects and template UI remain follow-up work.
