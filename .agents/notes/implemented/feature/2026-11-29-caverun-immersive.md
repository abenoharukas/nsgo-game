# Agent Note: Cave Run immersive play mode

Status: implemented

## Problem

Cave Run requested landscape orientation but left mobile system bars visible during gameplay, reducing the playable area around its HUD.

## Decision

The example sets `Loop.Immersive` while a run is active and clears it whenever play pauses, restarts into a menu, or reaches victory or game over.

## Alternatives considered

Changing global application flags would hide bars during menus as well. Toggling the loop's existing immersive property follows the engine lifecycle and keeps menus readable.

## Consequences

The example now demonstrates the intended phone behavior for immersive gameplay and menu restoration. Other examples remain unchanged.
