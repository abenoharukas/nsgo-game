### Added

- `game/resource`: material files accept optional `transmission` (`0` to `1`) and `ior` (`0` for the default `1.5`, otherwise a finite number of at least `1`) fields, validated on load; `scenemodel` does not draw them yet (#3221).
