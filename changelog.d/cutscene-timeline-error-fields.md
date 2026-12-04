### Fixed

- `game/cutscene`: NewTimelinePlayer nested-resource, custom-track, IK and dimension refusals now expose their cutscene field paths through `errors.As` while preserving existing error messages (#3175).
