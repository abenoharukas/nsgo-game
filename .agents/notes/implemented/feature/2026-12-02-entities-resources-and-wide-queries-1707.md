# Agent Note: Typed world resources and wide entity queries

Status: implemented

## Problem

Systems that need five or six components still had to combine a narrower query with sparse lookups. World snapshots also carried entity components but had no typed place for deterministic world-level state such as scores, RNG state or level metadata.

## Decision

`Each5` and `Each6` drive from the smallest required sparse set and preserve the existing mutation and pointer-lifetime contract. `Each3Opt` extends the optional-component contract to three required components. Typed resources use `SetResource`, `Resource` and `RemoveResource`, keyed without reflection by the same generic type tags as component stores. A resource is included in `WorldSnapshot` only when its type has a registered resource codec. Resource records are sorted by codec name, and restore decodes them into temporary state before committing entities, components and resources together.

Resources survive `World.Clear` so a caller can clear a level while retaining session state. `World.Reset` removes them along with active storage.

## Alternatives considered

- Keeping resources in an untyped `map[string]any` would make callers repeat string keys and would allow collisions across packages.
- Restoring resources after committing entities would make a malformed resource leave a partially restored world, violating the snapshot atomicity contract.
- Reflection-generated queries would support arbitrary widths but would add hot-loop overhead and weaken the existing static callback types.

## Consequences

Snapshots gain an optional `resources` array. Existing snapshots without resources continue to load. Resource codecs must be registered on the target world before restore, just like component codecs. Wide queries remain allocation-free and deterministic while adding explicit code for each supported arity.

## Verification

Focused tests cover resource survival across `Clear`, removal by `Reset`, deterministic snapshot round trips and atomic rejection of unknown resource codecs. Existing entity query tests continue to cover pointer safety and deterministic sparse-set iteration.
