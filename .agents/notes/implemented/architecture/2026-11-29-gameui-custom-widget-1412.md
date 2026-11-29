# Agent Note: External gameui custom widget adapter

Status: implemented

## Problem

The unexported methods of `gameui.Widget` prevented games from adding widgets that participate in layout, focus and hit testing. Panels could draw custom content but could not behave as controls.

## Decision

`CustomWidget` exposes measurement and drawing. `gameui.Custom` adapts it to the existing internal widget contract and carries size, flex, visibility and focus order fields. Optional `Focusable` and `HitTest` interfaces extend interaction without exposing the package's internal layout methods.

## Alternatives considered

### Export every method on Widget

That would make the internal layout and state machinery part of the public API and require every existing widget to expose implementation details. An adapter keeps the contract small.

### Keep custom drawing in Panel callbacks

Panel callbacks already draw visuals but cannot receive focus or hit testing. The adapter gives custom content the same interaction tree as built-in widgets.

## Consequences

Games can define focused custom controls without forking `gameui`. Custom screen-node registration and custom containers remain follow-up work under the broader issue.
