### Added

- Scene format v4 accepts rectangular `area` lights with a positive `size: [width, height]`. The renderer lights them from their center like a point light until rectangle shading lands, and refuses shadows and static baking on them (#3230).
