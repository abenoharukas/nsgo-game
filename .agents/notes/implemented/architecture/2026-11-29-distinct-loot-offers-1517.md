# Agent Note: Deterministic weighted sampling without replacement

Status: implemented

## Problem

`loot.Roller` draws each pick independently, so an offer assembled from several weighted picks can contain duplicates. Games had to duplicate stream and weight handling to build distinct upgrade or shop offers.

## Decision

`random.SampleWeighted` repeatedly calls `Stream.WeightedIndex`, zeroes each selected weight, and returns up to `k` distinct indices. It reuses caller storage when provided, skips zero-weight entries, and consumes only the deterministic stream draws needed for available picks.

## Alternatives considered

### Shuffle candidates uniformly

Uniform shuffling ignores weights and would require callers to implement a second weighted path. Sequential weighted picks preserve the existing `WeightedIndex` contract.

### Add offer state to `loot.Roller` immediately

A full pool and stock model needs format and save-state decisions beyond this reusable primitive. Keeping sampling in `random` lets loot, progression and shop systems compose it without changing existing table formats.

## Consequences

Offer builders can guarantee no duplicate candidates while preserving replay determinism. Pool YAML, prerequisites, rank gating, finite copies, and rerolls remain follow-up layers that can use this helper.
