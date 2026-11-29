### Changed

- `rpgdata`: enemies gain attack and defense, `Database` gains `Class` and `Enemy` lookups by id, and `Parse` and `Validate` now report every refusal as a located `*loaderr.Error` with the field path, line and fix (#1756).
