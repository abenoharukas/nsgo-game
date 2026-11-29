# Agent Note: Atomic inventory crafting

Status: implemented

## Problem

Crafting systems need to exchange multiple input stacks for outputs without losing inputs when outputs cannot fit.

## Decision

`inventory.Recipe` and `inventory.Craft` clone a container, remove validated inputs, add outputs, and commit the slot state only when every operation succeeds.

## Alternatives considered

Removing inputs before checking output capacity can destroy player items on a full bag. A separate transaction type would add state and API surface without improving this small exchange contract.

## Consequences

Games can layer stations and craft times over an atomic inventory exchange. Recipe YAML catalogs and asynchronous job timing remain follow-up work.
