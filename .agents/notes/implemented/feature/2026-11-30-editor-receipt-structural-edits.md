# Agent Note: Editor receipts include structural edits and no-op state

Status: implemented

## Problem

The editor MCP write tools reported field receipts for scalar edits but omitted object creation, removal, component removal, reparenting and layer moves. Clients also could not distinguish an all-no-op call from a successful change or tell whether that call added an undo step.

## Decision

`scene_edit` emits a structural `FieldChange` for add, remove, remove-component, reparent and layer-move operations. The receipt uses a stable field name (`object`, `component`, `parent` or `layer`) and reads the resolved value before and after the operation. `EditResult.Changed` and `ObjectFieldResult.Changed` report whether any receipt changed. Outside an agent turn, an all-no-op call removes the empty history group before returning.

The existing resolved-value and override plumbing remains in place. Instanced and inherited object writes remain refused until editor mutation methods can route those writes to their override documents.

## Alternatives considered

A separate structural receipt type would make clients branch on two result arrays and would duplicate the existing before/after contract. Reusing `FieldChange` keeps one receipt shape for all scene edits.

## Consequences

MCP clients can render one uniform change list and avoid retrying no-op writes or showing a phantom undo entry. Structural receipts expose the transition needed by review UIs. Instance and inheritance routing remains a separate implementation boundary.
