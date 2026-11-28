# Agent Note: Dropdown and popup menu model

Status: implemented

## Problem

Game UI lacked a reusable dropdown/context menu model and safe-area placement logic.

## Decision

Add `Menu` and `MenuItem` data with deterministic enabled-item navigation, plus `PlaceMenu` that flips above an owner or clamps to the safe area.

## Alternatives considered

- Per-screen popup implementations duplicate keyboard/gamepad skipping and edge handling.
- Allowing disabled separators into selection would make pointer and keyboard activation disagree.

## Consequences

Dropdowns, popup menus and context menus can share one tested model. Layer/focus integration and touch gesture wiring remain follow-up work.
