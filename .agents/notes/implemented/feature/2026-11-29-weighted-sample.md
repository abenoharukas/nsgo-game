# Agent Note: Weighted sampling without replacement

Status: implemented

## Problem

Loot offers need several distinct weighted choices, while repeated independent weighted rolls can return duplicates.

## Decision

`random.Stream.SampleWeighted` repeatedly selects a proportional remaining weight and zeros the selected entry. It preserves deterministic draw order and the stream's existing invalid-weight behavior.

## Alternatives considered

Shuffling all options ignores weights. A caller-side duplicate retry loop biases outcomes and can fail when few options remain.

## Consequences

Loot drafter implementations can request distinct offers from one seeded stream. Pool prerequisites, stock, and rerolls remain follow-up work.
