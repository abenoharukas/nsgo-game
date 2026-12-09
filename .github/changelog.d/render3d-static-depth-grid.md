### Added

- `render3d`: add `StaticDepthGrid`, `BuildStaticDepthGrid`, `StaticDepthCell`, `StaticDepthSource`, `StaticDepthGridOptions`, `StaticDepthFilter`, and `FilterStaticDepthSources` for spatially bucketed, frustum-culled depth-only grids with optional minimum triangle-area filtering and `StaticBatchSource` extraction; refactor `StaticShadowGrid` to share `StaticDepthGrid` (#3754).
