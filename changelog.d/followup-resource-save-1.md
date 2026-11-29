### Fixed

- `pkg/project`: `File.ApplyRuntime` applies the `runtime.memory.limitMB` entries of `macos` and `web`, which it looked up by `darwin` and `js` and so never applied, and `Clone` keeps an export preset's `name`, `features`, `tags`, `include` and `exclude`. `Parse` now refuses invalid values in those preset fields (#1664, #1428).
- `pkg/importsettings`: `Parse` refuses an out-of-range `maxSize`, an image `targets` entry for an unknown platform or with an unknown format or filter, and model `clips` with empty or overlapping slices, repeated names or sources, as well as material paths outside the project (#1429, #1430).
- `pkg/resource`: a shader material may no longer set the texture maps, `emissive`, `vertexColors`, `shading` or `toon`, `params` requires `shader`, and NaN or infinite material values are refused with the field that holds them (#1384, #1386).
