# Agent Note: Entity query exclusion

Status: implemented

## Problem

Entity systems commonly need to skip dead, sleeping, or otherwise excluded components, but the query API only offered inclusion predicates and forced a branch in every callback.

## Decision

Add `Each1Without[A, X]`, which drives the existing dense store and checks exclusion membership in O(1) without allocations or changing component storage.

## Alternatives considered

- Filtering a collected entity slice would allocate and lose the existing dense iteration cost model.
- Extending every query arity at once would broaden the API without evidence from this bounded issue slice.

## Consequences

Single-component systems can express exclusion directly while preserving deterministic traversal and existing deferred-structural-change rules. Multi-component exclusion builders remain a follow-up.

## Verification

Focused test confirms excluded entities are never visited.
