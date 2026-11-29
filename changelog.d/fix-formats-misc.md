### Fixed

- `game/ktx2`: `ParseFormat`, `game tex -format` and its completion accept `bc7`, `etc2-rgba`, `astc4x4` and `uastc`, the formats `game.yaml` texture targets and image sidecars already list, so a project that names one of them builds instead of failing with "unsupported format".
- `game/resource`: a material without UV settings no longer writes an empty `uv` block with zero `scale` and `offset`; animation graph transitions read `to` and one-shots read `fire` and `fadeOut` instead of failing on duplicated YAML keys; and `Library.Reload` updates held animation graphs and music pieces in place like every other kind.
- `game/rpgdata`: load errors are `*loaderr.Error` values with the field and line again, IDs are unique per category, learned skills must name a skill at a level within the class's cap, troops need a member and stat curves a value.
- `game/flow`: `MapEventDoc.SelectPage` matches pages against the event's self switches, and `ParseEvent` returns nil on error.
- `game/tooling/bench`: a strict report lists each unbaselined benchmark in `Results` as a failure, and `game bench -strict` keeps strict mode when it retries a timing-only regression.
