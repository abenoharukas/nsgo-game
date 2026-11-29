# Agent note: platformer scene markers at runtime

Status: implemented

Platformer2D already shipped an editor-openable `scenes/level1.scene.yaml`, but the runtime ignored it and loaded all marker positions from the character grid. `loadData` now parses the scene and `newWorld` reads its `kind` properties for the player, checkpoint, and goal markers. Collision tiles and collectible placement remain grid-driven, so existing playthrough behavior stays stable while edits to the scene markers affect runtime entry points.

The player marker's X comes from the scene while its standing Y remains derived from the support tile. This preserves the physics invariant that a new body starts grounded.
