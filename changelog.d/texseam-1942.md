### Added

- `pkg/tooling/texseam` checks and repairs seamless tiles (`texseam.Check`, `texseam.Fix`, `texseam.Merge`) and derives height, tangent-space normal and roughness maps (`texseam.Height`, `texseam.Normal`, `texseam.Roughness`) with explicit wrap or clamp edge sampling and a green channel chosen for `render3d` (`texseam.GreenUp`) or `lights2d` (`texseam.GreenDown`); output is byte-identical across runs (#1942).
