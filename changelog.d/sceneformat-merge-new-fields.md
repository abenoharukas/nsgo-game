### Fixed

- `game/sceneformat`: `Merge` keeps the sky (`top`, `horizonCurve`, `rotation`, `update`, `radianceSize`, `sunDiskScale`), environment post-processing (`adjustments`, `autoExposure`, `ssr`, `glow`, `ssao`, `antialiasing`), light (`bake`, `shadow`, `fade`, `projector`), camera `dof`, and object `csg`, `sound`, `soundZone` and `lightmap` fields instead of dropping them, and `Resolve` applies and deep-copies the `csg`, `sound`, `soundZone` and `lightmap` object overrides (#1390, #1394, #1396).
