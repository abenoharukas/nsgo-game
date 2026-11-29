# Agent Note: Two-finger gesture pan

Status: implemented

## Problem

Games could detect pinch scale but had to reimplement touch tracking to move a camera with two fingers.

## Decision

`GestureRecognizer.Pan` reports the deterministic midpoint delta between the two active touches on the latest move. The zero value remains safe and single-touch gestures report no pan.

## Alternatives considered

Exposing each touch's raw coordinates would force every caller to duplicate midpoint arithmetic and previous-frame tracking. Emitting a pan gesture event would lose the continuous delta needed by cameras.

## Consequences

Map and camera games can apply two-finger movement directly. Touch claiming and camera helpers remain follow-up work.
