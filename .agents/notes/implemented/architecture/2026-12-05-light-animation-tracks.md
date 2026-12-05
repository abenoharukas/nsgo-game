# Agent Note: Timeline animation tracks for 3D lights

Status: implemented

## Problem

3D timeline animation tracks updated object transforms but could not drive the light attached to a scene object, preventing authored lighting changes during cutscenes.

## Decision

Index built scene lights by object ID and apply numeric light properties plus interpolated RGBA color tracks through the same weighted animation evaluation used by object fields. Snapshots restore the complete light document and synchronize the built light runtime copy; spot cone values are kept valid while blending.

## Consequences

Light animation now follows timeline easing, seeking and reset semantics, while runtime light documents stay synchronized with authored scene objects.

## Alternatives considered

A separate light track kind would duplicate animation clip loading and easing behavior and would not compose with existing property tracks.
