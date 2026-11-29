# Agent Note: platformer scene markers at runtime

Status: implemented

## Problem

The platformer template shipped scene marker data that the runtime ignored, so editor changes to player, checkpoint, and goal markers had no effect.

## Decision

Platformer2D already shipped an editor-openable `scenes/level1.scene.yaml`, but the runtime ignored it and loaded all marker positions from the character grid. `loadData` now parses the scene and `newWorld` reads its `kind` properties for the player, checkpoint, and goal markers. Collision tiles and collectible placement remain grid-driven, so existing playthrough behavior stays stable while edits to the scene markers affect runtime entry points.

The player marker's X comes from the scene while its standing Y remains derived from the support tile. This preserves the physics invariant that a new body starts grounded.

## Alternatives considered

Copying marker coordinates into Go would keep the old loader simple but leave the scene as an unused authoring artifact. Reading the scene at runtime preserves one source of truth for marker placement.

## Consequences

Template marker edits now affect playthrough entry points. Collision and collectible behavior continue to use the grid and require no scene migration.
