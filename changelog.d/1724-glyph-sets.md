### Added

- `pkg/input`: `GlyphSet` is a strict version 1 YAML glyph-set file mapping device families and input tokens to prompt labels, icon keys and glyphs; `input.ParseGlyphSet` refuses unknown fields, trailing documents and empty entries, and `input.EncodeGlyphSet` writes it deterministically. Errors are `*loaderr.Error` values with the field and line, and the format is listed on the File Formats page. Resolving prompts from the player's bindings is not part of it yet (#1724).
