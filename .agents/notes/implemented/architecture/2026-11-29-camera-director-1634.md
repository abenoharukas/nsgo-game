# Agent Note: Virtual camera director

Status: implemented

## Problem

A 3D game could configure a `scene3d.Camera`, but it had no deterministic arbitration layer for gameplay cameras, cutscene overrides, transitions, or camera impulses. Unity developers looking for Cinemachine-style virtual cameras had to implement priority and blend state in each game.

## Decision

`scene3d.Director` owns named `VirtualCamera` poses and selects the highest priority camera with name-based tie breaking. `Step(dt)` advances one fixed-step transition and returns the pose to render. A `Solo` camera overrides priority selection until cleared, and `Impulse` applies a decaying offset along the selected camera's local right axis. Camera state remains in Go values, so selection, interpolation, and shake are deterministic and do not require a goroutine or editor asset.

## Alternatives considered

Putting priority and transition state on `Camera` would preserve a smaller API, but one camera value cannot represent competing gameplay and cutscene sources. A callback-based director would defer arbitration to callers and make tie-breaking inconsistent. The director keeps arbitration in one reusable value type.

## Consequences

Games must call `Step` once per fixed update and pass its returned camera to rendering. The director sorts registered cameras on each step, which favors deterministic behavior and simple replacement over a zero-allocation hot path. Camera shake is positional and local-right only, so games needing rotational or per-axis effects should compose those into their virtual-camera poses before registration.
