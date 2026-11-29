# Agent Note: Match-3 board core

Status: implemented

## Problem

Match-3 games need deterministic run detection and swaps that reject moves which create no match. No shared board package existed for the proposed match-3 template.

## Decision

`pkg/match3.Board` stores a rectangular integer grid, detects horizontal and vertical runs of at least three non-zero pieces, and swaps adjacent cells only when the resulting board has a match. Results are sorted for stable replays.

## Alternatives considered

Scanning only one direction misses crossing and vertical runs. Accepting every adjacent swap would let invalid moves consume turns and diverge from standard match-3 rules.

## Consequences

Future match-3 templates can add cascades, blockers, goals, and YAML level loading on this deterministic core.
