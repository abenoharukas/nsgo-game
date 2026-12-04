# Agent Note: Consolidate scene3d frustum queries

Status: implemented

## Problem

`scene3d.Scene` exposed three overlapping frustum query entry points. `CullFrustum` and `QueryFrustumVolume` accepted an extracted frustum, while `QueryFrustum` accepted a view-projection matrix and delegated to the first method. Keeping duplicate names increased the experimental API surface without adding behavior.

## Decision

`QueryFrustum(viewProjection)` remains the allocating convenience query for callers with a camera matrix. `CullFrustumInto(frustum, out)` remains the reusable zero-allocation path for callers that already have a frustum. The duplicate allocating `CullFrustum` and `QueryFrustumVolume` methods are removed before `scene3d` is promoted to stable. Internal tests use `CullFrustumInto` for extracted frustums.

## Alternatives considered

- Keep all three methods and deprecate the aliases. Rejected because deprecation would preserve the duplicate contract through a stable release without serving a distinct use case.
- Replace `QueryFrustum(viewProjection)` with a frustum-only method. Rejected because camera callers commonly have a view-projection matrix and the existing convenience method is the least disruptive entry point to retain.

## Consequences

Callers that used either removed alias must switch to `CullFrustumInto`, passing a reusable or nil output slice. Existing matrix-based callers continue using `QueryFrustum`. The package keeps one allocating and one reusable query path with explicit allocation behavior.
