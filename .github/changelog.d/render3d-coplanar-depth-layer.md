### Added

- `game/render3d`: per-material screen-invariant coplanar depth layering (`DepthLayer` in `[-MaxDepthLayer, MaxDepthLayer]` on `Material`, `MaterialUniforms`, `UnlitMaterial`, `PBRMaterial`, `PBRDrawUniform`, and `StaticPaletteSlot`, plus `ApplyDepthLayer`, `ClampDepthLayer`, `DepthLayerWGSL`, `static_palette_depth_layer`, and `static_palette_ior`) to eliminate Z-fighting between coplanar materials across built-in and `StaticMegaBatch` pipelines without shifting screen-space XY positions or splitting draw batches.
