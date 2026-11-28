# Agent Note: Settings binding conflicts

Status: implemented

## Problem

Control rebinding silently allowed duplicate actions and used generic controller labels that did not match the connected family.

## Decision

Control rebinding checks conflicts within configurable action groups and supports swap, clear and refuse policies. Binding labels use the connected controller family while retaining generic fallbacks and readable physical key names.

## Alternatives considered

- Refuse every duplicate globally. Menu and gameplay groups may intentionally share keys, so conflict scope follows the action group.
- Keep generic labels. Platform-specific face-button names are clearer and match the controller in hand.

## Consequences

Games can choose conflict behavior without changing the settings screen, and controller labels are clearer. Prompt labels outside the menu remain shared work for the prompt system.
