# Tilemap DrawAtlas batching

`Tilemap.SetAtlasBatching(true)` enables DrawAtlas runs for compatible tiles while preserving legacy operation ordering by default. Tinted, flipped, animated and incompatible image runs remain isolated so visible ordering is unchanged.
